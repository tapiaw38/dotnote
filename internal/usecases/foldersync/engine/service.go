package engine

import (
	"context"
	"crypto/sha256"
	"dotnote/internal/adapters/datasources/markdownio"
	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"dotnote/internal/domain"

	"github.com/google/uuid"
)

type Files interface {
	Resolve(string) (string, error)
	ReadConfig() ([]Binding, error)
	WriteConfig([]Binding) error
	WriteNote(string, string, string) error
	ReadNote(string, string) (string, bool, error)
	Available(string) bool
	Subfolders(string) ([]string, error)
	IsRepository(string) bool
	RemoveNote(string, string) error
	ReadImage(folder, rel string, probe bool) (Image, error)
	SystemFolders() []string
	PathKey(string) string
}

var (
	ErrNoBinding        = apperrors.NewApplicationError(mappings.FolderSyncNoBindingError, nil)
	ErrAmbiguousBinding = apperrors.NewApplicationError(mappings.FolderSyncAmbiguousBindingError, nil)
)

type PausedError struct{ NotebookID string }

func (e *PausedError) Error() string {
	return mappings.FolderSyncPausedError.Message
}

type Binding = domain.FolderBinding

const (
	StateActive = "active"
	StatePaused = "paused"
	StateError  = "error"
)

const missedBeforePause = 2

type FileState = domain.FolderFileState
type Service struct {
	mu      sync.Mutex
	library libraryRepo.Repository
	scanner interface {
		ScanFolder(string) (markdownio.ImportScan, error)
	}
	files      Files
	bindings   []Binding
	dirty      bool
	onImport   func()
	home       string
	private    []string
	missed     map[string]int
	onState    func()
	pollMu     sync.Mutex
	pollCancel context.CancelFunc
	pollWG     sync.WaitGroup
}

func New(library libraryRepo.Repository, scanner interface {
	ScanFolder(string) (markdownio.ImportScan, error)
}, files Files) *Service {
	b, _ := files.ReadConfig()
	for i := range b {
		if b[i].State == "" {
			b[i].State = StateActive
		}
	}
	return &Service{library: library, scanner: scanner, files: files, bindings: b, missed: map[string]int{}}
}
func (s *Service) Status() []Binding {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status()
}

func (s *Service) SetImportListener(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onImport = fn
}

func (s *Service) SetStateListener(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onState = fn
}

func (s *Service) notifyState(before map[string]string) {
	s.mu.Lock()
	listener, changed := s.onState, !maps.Equal(before, s.states())
	s.mu.Unlock()
	if changed && listener != nil {
		listener()
	}
}

func (s *Service) states() map[string]string {
	states := map[string]string{}
	for _, b := range s.bindings {
		states[b.NotebookID] = b.State
		for _, p := range slices.Sorted(maps.Keys(b.Files)) {
			if b.Files[p].Missing {
				states[b.NotebookID] += "\x00" + p
			}
		}
	}
	return states
}

func (s *Service) Enable(folder, notebookID string, only []string) ([]Binding, error) {
	s.mu.Lock()
	defer s.notifyState(s.states())
	defer s.mu.Unlock()
	resolved, err := s.files.Resolve(folder)
	if err != nil {
		return nil, err
	}
	lib, err := s.library.GetLibrary(context.Background())
	if err != nil {
		return nil, err
	}
	if !lib.HasNotebook(notebookID) {
		return nil, apperrors.NewApplicationError(mappings.FolderSyncNotebookNotFoundError, nil)
	}
	next := []Binding{}
	for _, b := range s.bindings {
		if b.NotebookID != notebookID && b.Folder != resolved {
			next = append(next, b)
		}
	}
	if len(only) == 0 {
		only = nil
	}
	binding := Binding{NotebookID: notebookID, Folder: resolved, Only: only, Files: map[string]FileState{}, State: StateActive}
	delete(s.missed, notebookID)
	next = append(next, binding)
	if err := s.files.WriteConfig(next); err != nil {
		return nil, err
	}
	s.bindings = next
	_, syncErr := s.syncBinding(len(next) - 1)
	if err := errors.Join(syncErr, s.writeConfig()); err != nil {
		return nil, err
	}
	return s.status(), nil
}
func (s *Service) Disable(id string) ([]Binding, error) {
	s.mu.Lock()
	defer s.notifyState(s.states())
	defer s.mu.Unlock()
	next := []Binding{}
	for _, b := range s.bindings {
		if b.NotebookID != id {
			next = append(next, b)
		}
	}
	if err := s.files.WriteConfig(next); err != nil {
		return nil, err
	}
	s.bindings = next
	s.dirty = false
	return s.status(), nil
}

func (s *Service) SyncNote(noteID string, expectedUpdatedAt float64, authorize func() bool) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lib, err := s.library.GetLibrary(context.Background())
	if err != nil {
		return "", err
	}
	var note *domain.Note
	for i := range lib.Notes {
		if lib.Notes[i].ID == noteID && lib.Notes[i].DeletedAt == nil {
			note = &lib.Notes[i]
			break
		}
	}
	if note == nil || note.UpdatedAt != expectedUpdatedAt {
		return "", apperrors.NewApplicationError(mappings.FolderSyncStaleNoteError, nil)
	}
	if note.ConflictCopy {
		return "", apperrors.NewApplicationError(mappings.FolderSyncConflictCopyError, nil)
	}
	books := map[string]domain.Notebook{}
	for _, book := range lib.Notebooks {
		books[book.ID] = book
	}
	type syncTarget struct {
		index int
		path  string
	}
	var targets []syncTarget
	for i, binding := range s.bindings {
		if note.NotebookID == nil {
			continue
		}
		inScope := false
		for id := note.NotebookID; id != nil; {
			book, ok := books[*id]
			if !ok {
				break
			}
			if *id == binding.NotebookID {
				inScope = true
				break
			}
			id = book.ParentID
		}
		if !inScope {
			continue
		}
		path := notePath(books, binding.NotebookID, *note)
		if path != "" {
			legacy := noteFile(legacySafe, books, binding.NotebookID, *note)
			if _, exists, err := s.files.ReadNote(binding.Folder, legacy); legacy != path && err == nil && exists {
				path = legacy
			}
			path = s.filePath(binding, note.ID, path)
		}
		if skipped(binding, note.ID) {
			return "", apperrors.NewApplicationError(mappings.FolderSyncNoteSkippedError, nil)
		}
		if path != "" && (binding.Only == nil || slices.Contains(binding.Only, path)) {
			targets = append(targets, syncTarget{index: i, path: path})
		}
	}
	if len(targets) == 0 {
		return "", ErrNoBinding
	}
	if len(targets) > 1 {
		return "", ErrAmbiguousBinding
	}
	target := targets[0]
	binding := s.bindings[target.index]
	if !s.files.Available(binding.Folder) {
		return "", &PausedError{NotebookID: binding.NotebookID}
	}
	prior, known := binding.Files[target.path]
	if known && prior.Skip {
		return "", apperrors.NewApplicationError(mappings.FolderSyncFileSkippedError, nil)
	}
	if known && prior.NoteID != note.ID {
		for _, other := range lib.Notes {
			if other.ID == prior.NoteID && other.DeletedAt == nil {
				return "", apperrors.NewApplicationError(mappings.FolderSyncFileTakenError, nil)
			}
		}
	}
	current, exists, err := s.files.ReadNote(binding.Folder, target.path)
	if err != nil {
		return "", apperrors.NewApplicationError(mappings.FolderSyncReadFileError, nil)
	}
	if !exists && known && prior.NoteID == note.ID {
		return "", apperrors.NewApplicationError(mappings.FolderSyncFileMissingError, nil)
	}
	written := exists && current == note.Body
	if exists && !written && (!known || prior.Conflict || hash(current) != prior.Hash) {
		return "", apperrors.NewApplicationError(mappings.FolderSyncDifferentFileError, nil)
	}
	if authorize != nil && !authorize() {
		return "", apperrors.NewApplicationError(mappings.FolderSyncRevokedError, nil)
	}
	if !written {
		if err := s.files.WriteNote(binding.Folder, target.path, note.Body); err != nil {
			return "", apperrors.NewApplicationError(mappings.FolderSyncWriteFileError, nil)
		}
		current, exists, err = s.files.ReadNote(binding.Folder, target.path)
		if err != nil || !exists || current != note.Body {
			return "", apperrors.NewApplicationError(mappings.FolderSyncVerifyFileError, nil)
		}
	}
	files := maps.Clone(binding.Files)
	if files == nil {
		files = map[string]FileState{}
	}
	files[target.path] = FileState{NoteID: note.ID, Hash: hash(note.Body)}
	if prior.Conflict && binding.Conflicts > 0 {
		binding.Conflicts--
	}
	binding.Files = files
	s.bindings[target.index] = binding
	s.dirty = true
	if err := s.writeConfig(); err != nil {
		return "", apperrors.NewApplicationError(mappings.FolderSyncStateSaveError, nil)
	}
	return target.path, nil
}

func (s *Service) SyncNow() error {
	s.mu.Lock()
	var errs []error
	imported := false
	before := s.states()
	for i := range s.bindings {
		changed, err := s.syncBinding(i)
		imported = imported || changed
		if err != nil {
			errs = append(errs, err)
		}
	}
	err := errors.Join(append(errs, s.writeConfig())...)
	listener, onState := s.onImport, s.onState
	changedState := !maps.Equal(before, s.states())
	s.mu.Unlock()
	if imported && listener != nil {
		listener()
	}
	if changedState && onState != nil {
		onState()
	}
	return err
}

func (s *Service) writeConfig() error {
	if !s.dirty {
		return nil
	}
	if err := s.files.WriteConfig(s.bindings); err != nil {
		return err
	}
	s.dirty = false
	return nil
}

func (s *Service) syncBinding(index int) (bool, error) {
	previous := s.bindings[index]
	next := previous
	next.Files = maps.Clone(previous.Files)
	changed, err := s.syncOne(&next)
	switch {
	case err == nil:
		delete(s.missed, previous.NotebookID)
		next.LastError, next.State = "", StateActive
	default:
		next = previous
		next.LastError = apperrors.Wrap(mappings.FolderSyncUnexpectedError, err).Message()
		if s.files.Available(previous.Folder) {
			delete(s.missed, previous.NotebookID)
			next.State = StateError
		} else if s.missed[previous.NotebookID]++; s.missed[previous.NotebookID] >= missedBeforePause {
			next.State = StatePaused
		}
	}
	if next.State != previous.State || next.LastError != previous.LastError || next.Conflicts != previous.Conflicts || !maps.Equal(next.Files, previous.Files) {
		s.dirty = true
		s.bindings[index] = next
	}
	return changed, err
}

func (s *Service) syncOne(binding *Binding) (bool, error) {
	scan, err := s.scanner.ScanFolder(binding.Folder)
	if err != nil {
		return false, fmt.Errorf("Folder sync %q: %w", binding.Folder, err)
	}
	var changed bool
	err = libraryRepo.Apply(context.Background(), s.library, func(data *domain.Library) (bool, error) {
		if !data.HasNotebook(binding.NotebookID) {
			return false, apperrors.NewApplicationError(mappings.FolderSyncNotebookNotFoundError, nil)
		}
		var err error
		changed, err = s.reconcile(binding, data, scan, false)
		return changed, err
	})
	return changed && err == nil, err
}

func (s *Service) reconcile(binding *Binding, data *domain.Library, scan markdownio.ImportScan, restore bool) (bool, error) {
	external := map[string]markdownio.ImportFile{}
	spell := s.speller()
	for _, f := range scan.Files {
		path := spell(relative(f))
		if binding.Only == nil || slices.Contains(binding.Only, path) {
			external[path] = f
		}
	}
	books := map[string]domain.Notebook{}
	for _, b := range data.Notebooks {
		books[b.ID] = b
	}
	subtree := map[string]bool{binding.NotebookID: true}
	for changed := true; changed; {
		changed = false
		for _, b := range data.Notebooks {
			if b.ParentID != nil && subtree[*b.ParentID] && !subtree[b.ID] {
				subtree[b.ID] = true
				changed = true
			}
		}
	}
	for p := range external {
		if utf8.ValidString(p) {
			continue
		}
		var stored string
		if raw, err := json.Marshal(p); err == nil && json.Unmarshal(raw, &stored) == nil {
			if state, ok := binding.Files[stored]; ok {
				binding.Files[p] = state
				delete(binding.Files, stored)
			}
		}
	}
	skip := map[string]bool{}
	for p, state := range binding.Files {
		if state.Skip {
			skip[state.NoteID] = true
			delete(external, p)
		}
	}
	for _, p := range slices.Sorted(maps.Keys(binding.Files)) {
		spell(p)
	}
	computed := map[int]string{}
	ids := map[string]int{}
	for i, n := range data.Notes {
		if n.DeletedAt == nil && n.NotebookID != nil && subtree[*n.NotebookID] && !skip[n.ID] && !n.ConflictCopy {
			if p := notePath(books, binding.NotebookID, n); p != "" {
				p = spell(p)
				if legacy := spell(noteFile(legacySafe, books, binding.NotebookID, n)); legacy != p {
					if _, exists := external[legacy]; exists {
						p = legacy
					}
				}
				computed[i], ids[n.ID] = p, i
			}
		}
	}
	candidates := slices.Collect(maps.Values(computed))
	for p, state := range binding.Files {
		if _, ok := ids[state.NoteID]; ok {
			candidates = append(candidates, p)
		}
	}
	unlisted := map[string]bool{}
	for _, p := range candidates {
		if _, listed := external[p]; listed || binding.Files[p].Skip || binding.Only != nil && !slices.Contains(binding.Only, p) || spell(p) != p {
			continue
		}
		body, exists, err := s.files.ReadNote(binding.Folder, p)
		if err != nil {
			return false, err
		}
		if exists {
			external[p] = markdownio.ImportFile{Body: body, UpdatedAt: float64(time.Now().UnixMilli())}
			unlisted[p] = true
		}
	}
	bound := map[int]string{}
	for p, state := range binding.Files {
		i, ok := ids[state.NoteID]
		if _, exists := external[p]; !ok || !exists {
			continue
		}
		if _, exists := external[computed[i]]; exists && computed[i] != p {
			continue
		}
		if current, ok := bound[i]; !ok || p == computed[i] || current != computed[i] && p < current {
			bound[i] = p
		}
	}
	local := map[string]int{}
	for i, p := range bound {
		local[p] = i
	}
	for i := range data.Notes {
		p, ok := computed[i]
		if _, isBound := bound[i]; !ok || isBound {
			continue
		}
		if j, taken := local[p]; taken && bound[j] == p {
			continue
		}
		local[p] = i
	}
	for p := range local {
		if binding.Only != nil && !slices.Contains(binding.Only, p) {
			delete(local, p)
		}
	}
	if len(binding.Only) == 1 && len(local) == 1 {
		for _, i := range local {
			local = map[string]int{binding.Only[0]: i}
		}
	}
	if binding.Files == nil {
		binding.Files = map[string]FileState{}
	}
	for p, state := range binding.Files {
		if state.Skip {
			delete(local, p)
		}
		state.Missing = false
		binding.Files[p] = state
	}
	if !restore {
		placed := map[int]bool{}
		for p, i := range local {
			if _, exists := external[p]; exists {
				placed[i] = true
			}
		}
		gone := map[int]string{}
		for _, p := range slices.Sorted(maps.Keys(binding.Files)) {
			state := binding.Files[p]
			i, ok := ids[state.NoteID]
			if _, exists := external[p]; !ok || exists || state.Skip || placed[i] {
				continue
			}
			if _, chosen := gone[i]; !chosen || p == computed[i] {
				gone[i] = p
			}
		}
		for p, i := range local {
			if _, waiting := gone[i]; waiting {
				delete(local, p)
			}
		}
		for _, p := range gone {
			state := binding.Files[p]
			state.Missing = true
			binding.Files[p] = state
			delete(local, p)
		}
	}
	binding.Conflicts = 0
	paths := map[string]bool{}
	for p := range external {
		paths[p] = true
	}
	for p := range local {
		paths[p] = true
	}
	for p, state := range binding.Files {
		if !state.Skip {
			paths[p] = true
		}
	}
	changedData := false
	for p := range paths {
		f, fok := external[p]
		i, lok := local[p]
		prior, pok := binding.Files[p]
		if fok && lok {
			eh, lh := hash(f.Body), hash(data.Notes[i].Body)
			if !pok {
				state := FileState{NoteID: data.Notes[i].ID, Hash: eh, Conflict: eh != lh}
				if state.Conflict {
					binding.Conflicts++
				}
				binding.Files[p] = state
				continue
			}
			ec, lc := eh != prior.Hash, lh != prior.Hash
			if ec && lc && eh != lh {
				binding.Conflicts++
				prior.Conflict = true
				binding.Files[p] = prior
				continue
			}
			if prior.Conflict && eh != lh {
				binding.Conflicts++
				continue
			}
			if ec && !lc {
				data.Notes[i].Body = f.Body
				data.Notes[i].UpdatedAt = f.UpdatedAt
				changedData = true
			} else if lc && !ec {
				if err := s.files.WriteNote(binding.Folder, p, data.Notes[i].Body); err != nil {
					return false, err
				}
			}
			binding.Files[p] = FileState{NoteID: data.Notes[i].ID, Hash: hash(data.Notes[i].Body)}
		} else if fok && !lok {
			if unlisted[p] || isTrashed(data, prior.NoteID) {
				continue
			}
			id := uuid.NewString()
			parent, err := ensureBooks(data, binding.NotebookID, f.Sections)
			if err != nil {
				return false, err
			}
			at := f.UpdatedAt
			data.Notes = append(data.Notes, domain.Note{ID: id, NotebookID: &parent, Title: f.Title, Body: f.Body, Tags: []string{}, Status: "Active", CreatedAt: &at, UpdatedAt: at})
			binding.Files[p] = FileState{NoteID: id, Hash: hash(f.Body)}
			changedData = true
		} else if !fok && lok {
			if err := s.files.WriteNote(binding.Folder, p, data.Notes[i].Body); err != nil {
				return false, err
			}
			binding.Files[p] = FileState{NoteID: data.Notes[i].ID, Hash: hash(data.Notes[i].Body)}
		}
	}
	return changedData, nil
}

func (s *Service) speller() func(string) string {
	spelled := map[string]string{}
	return func(p string) string {
		key := s.files.PathKey(p)
		if known, ok := spelled[key]; ok {
			return known
		}
		spelled[key] = p
		return p
	}
}

func (s *Service) filePath(binding Binding, noteID, computed string) string {
	for _, p := range slices.Sorted(maps.Keys(binding.Files)) {
		if !binding.Files[p].Skip && s.files.PathKey(p) == s.files.PathKey(computed) {
			computed = p
			break
		}
	}
	exists := func(p string) bool {
		_, ok, err := s.files.ReadNote(binding.Folder, p)
		return err == nil && ok
	}
	if exists(computed) {
		return computed
	}
	var synced []string
	for _, p := range slices.Sorted(maps.Keys(binding.Files)) {
		if state := binding.Files[p]; state.NoteID == noteID && !state.Skip {
			if exists(p) {
				return p
			}
			synced = append(synced, p)
		}
	}
	if len(synced) > 0 && !slices.Contains(synced, computed) {
		return synced[0]
	}
	return computed
}

func skipped(binding Binding, noteID string) bool {
	for _, state := range binding.Files {
		if state.Skip && state.NoteID == noteID {
			return true
		}
	}
	return false
}
func (s *Service) StartPolling(interval time.Duration) {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	s.pollMu.Lock()
	if s.pollCancel != nil {
		s.pollMu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.pollCancel = cancel
	s.pollWG.Add(1)
	s.pollMu.Unlock()
	go func() {
		defer s.pollWG.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_ = s.SyncNow()
			}
		}
	}()
}
func (s *Service) StopPolling() {
	s.pollMu.Lock()
	cancel := s.pollCancel
	s.pollCancel = nil
	s.pollMu.Unlock()
	if cancel != nil {
		cancel()
		s.pollWG.Wait()
	}
}
func (s *Service) status() []Binding {
	out := make([]Binding, len(s.bindings))
	for i, binding := range s.bindings {
		out[i] = binding
		out[i].Files = maps.Clone(binding.Files)
		out[i].Only = append([]string(nil), binding.Only...)
	}
	return out
}
func relative(f markdownio.ImportFile) string {
	if f.RelativePath != "" {
		return filepath.ToSlash(f.RelativePath)
	}
	return strings.Join(append(f.Sections, f.Title+".md"), "/")
}
func hash(v string) string                  { x := sha256.Sum256([]byte(v)); return hex.EncodeToString(x[:]) }
func NotebookFolderName(name string) string { return safe(name) }
func safe(v string) string {
	return cleanName(v, func(v string) int {
		n := 100
		for n > 0 && !utf8.RuneStart(v[n]) {
			n--
		}
		return n
	})
}

func legacySafe(v string) string {
	return cleanName(v, func(string) int { return 100 })
}

func cleanName(v string, cut func(string) int) string {
	v = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\\|?*`, r) || r < 32 {
			return '-'
		}
		return r
	}, v)
	v = strings.TrimRight(v, ". ")
	if len(v) > 100 {
		v = v[:cut(v)]
	}
	if v == "" {
		return "Untitled"
	}
	if !filepath.IsLocal(v) {
		return "_" + v
	}
	return v
}
func notePath(books map[string]domain.Notebook, root string, n domain.Note) string {
	return noteFile(safe, books, root, n)
}

func noteFile(safe func(string) string, books map[string]domain.Notebook, root string, n domain.Note) string {
	parts := []string{safe(n.Title) + ".md"}
	id := n.NotebookID
	for id != nil && *id != root {
		b, ok := books[*id]
		if !ok {
			return ""
		}
		parts = append([]string{safe(b.Name)}, parts...)
		id = b.ParentID
	}
	if id == nil {
		return ""
	}
	return strings.Join(parts, "/")
}
func isTrashed(l *domain.Library, id string) bool {
	for _, n := range l.Notes {
		if n.ID == id && n.DeletedAt != nil {
			return true
		}
	}
	return false
}
func ensureBooks(l *domain.Library, root string, sections []string) (string, error) {
	parent := root
	for _, name := range sections {
		found := ""
		for _, b := range l.Notebooks {
			if b.ParentID != nil && *b.ParentID == parent && b.Name == name {
				found = b.ID
				break
			}
		}
		if found == "" {
			found = uuid.NewString()
			p := parent
			l.Notebooks = append(l.Notebooks, domain.Notebook{ID: found, Name: name, ParentID: &p})
		}
		parent = found
	}
	return parent, nil
}
