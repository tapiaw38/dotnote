package engine

import (
	"context"
	"dotnote/internal/adapters/datasources/markdownio"
	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"dotnote/internal/domain"
)

type RelinkRequest struct {
	NotebookID string
	Folder     string
	Restricted bool
}

type RelinkPreview struct {
	Previous   string   `json:"previous"`
	Folder     string   `json:"folder"`
	Known      int      `json:"known"`
	Matched    int      `json:"matched"`
	Created    int      `json:"created"`
	Updated    int      `json:"updated"`
	Edited     int      `json:"edited"`
	Imported   int      `json:"imported"`
	Conflicts  int      `json:"conflicts"`
	Subfolders []string `json:"subfolders"`
}

func (s *Service) Binding(notebookID string) (Binding, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, b := range s.status() {
		if b.NotebookID == notebookID {
			return b, true
		}
	}
	return Binding{}, false
}

func (s *Service) Available(folder string) bool { return s.files.Available(folder) }

type journal struct {
	Files
	dry      bool
	root     string
	created  []string
	previous map[string]string
}

func (j *journal) WriteNote(root, rel, body string) error {
	current, existed, err := j.ReadNote(root, rel)
	if err != nil {
		return err
	}
	j.root = root
	switch {
	case !existed:
		j.created = append(j.created, rel)
	case current != body:
		if j.previous == nil {
			j.previous = map[string]string{}
		}
		if _, kept := j.previous[rel]; !kept {
			j.previous[rel] = current
		}
	}
	if j.dry {
		return nil
	}
	return j.Files.WriteNote(root, rel, body)
}

func (j *journal) undo() {
	for _, rel := range j.created {
		_ = j.Files.RemoveNote(j.root, rel)
	}
	for rel, body := range j.previous {
		_ = j.Files.WriteNote(j.root, rel, body)
	}
}

func rematch(binding *Binding, scan markdownio.ImportScan) {
	external := map[string]string{}
	externalHashes := map[string]int{}
	for _, f := range scan.Files {
		external[relative(f)] = hash(f.Body)
		externalHashes[hash(f.Body)]++
	}
	knownHashes := map[string]int{}
	for _, state := range binding.Files {
		knownHashes[state.Hash]++
	}
	found := map[string]string{}
	for p, h := range external {
		if _, known := binding.Files[p]; !known {
			found[h] = p
		}
	}
	for _, p := range slices.Sorted(maps.Keys(binding.Files)) {
		state := binding.Files[p]
		if _, present := external[p]; present || knownHashes[state.Hash] != 1 || externalHashes[state.Hash] != 1 {
			continue
		}
		if q, ok := found[state.Hash]; ok {
			binding.Files[q] = state
			delete(binding.Files, p)
			if i := slices.Index(binding.Only, p); i >= 0 {
				binding.Only[i] = q
			}
		}
	}
}

func (s *Service) checkRelink(data *domain.Library, req RelinkRequest) (int, string, error) {
	index := slices.IndexFunc(s.bindings, func(b Binding) bool { return b.NotebookID == req.NotebookID })
	if index < 0 || !data.HasNotebook(req.NotebookID) {
		return 0, "", apperrors.NewApplicationError(mappings.FolderSyncNotLinkedError, nil)
	}
	if req.Restricted {
		if s.files.Available(s.bindings[index].Folder) {
			return 0, "", apperrors.NewApplicationError(mappings.FolderSyncLinkAvailableError, nil)
		}
		folder, err := s.linkable(req.Folder, req.NotebookID)
		return index, folder, err
	}
	if !filepath.IsAbs(req.Folder) {
		return 0, "", apperrors.NewApplicationError(mappings.FolderSyncFolderInvalidError, nil)
	}
	folder, err := s.files.Resolve(req.Folder)
	if err != nil || !s.files.Available(folder) {
		return 0, "", apperrors.NewApplicationError(mappings.FolderSyncFolderNotFoundError, nil)
	}
	for _, other := range s.bindings {
		if other.NotebookID == req.NotebookID {
			continue
		}
		if path := s.resolved(other.Folder); within(folder, path) || within(path, folder) {
			return 0, "", apperrors.NewApplicationError(mappings.FolderSyncOverlapNotebookError, nil)
		}
	}
	return index, folder, nil
}

type relinked struct {
	binding Binding
	preview RelinkPreview
	books   []string
	notes   map[string]bool
	edited  map[string]edited
}

type edited struct {
	before domain.Note
	body   string
}

func (r relinked) remove(data *domain.Library) error {
	data.Notes = slices.DeleteFunc(data.Notes, func(n domain.Note) bool { return r.notes[n.ID] })
	data.Notebooks = slices.DeleteFunc(data.Notebooks, func(b domain.Notebook) bool { return slices.Contains(r.books, b.ID) })
	for i, note := range data.Notes {
		if old, ok := r.edited[note.ID]; ok && note.Body == old.body {
			data.Notes[i].Body, data.Notes[i].UpdatedAt = old.before.Body, old.before.UpdatedAt
		}
	}
	return nil
}

func (s *Service) apply(data *domain.Library, req RelinkRequest, log *journal) (relinked, error) {
	index, folder, err := s.checkRelink(data, req)
	if err != nil {
		return relinked{}, err
	}
	scan, err := s.scanner.ScanFolder(folder)
	if err != nil {
		return relinked{}, err
	}
	next := s.bindings[index]
	next.Folder, next.Files, next.Only = folder, maps.Clone(next.Files), slices.Clone(next.Only)
	if next.Files == nil {
		next.Files = map[string]FileState{}
	}
	result := relinked{preview: RelinkPreview{Previous: s.bindings[index].Folder, Folder: folder, Subfolders: []string{}}, notes: map[string]bool{}, edited: map[string]edited{}, books: []string{}}
	rematch(&next, scan)
	present := map[string]bool{}
	for _, f := range scan.Files {
		present[relative(f)] = true
	}
	for p, state := range next.Files {
		if state.Skip {
			continue
		}
		result.preview.Known++
		if present[p] {
			result.preview.Matched++
		}
	}
	notes := map[string]domain.Note{}
	for _, note := range data.Notes {
		notes[note.ID] = note
	}
	books := map[string]bool{}
	for _, book := range data.Notebooks {
		books[book.ID] = true
	}
	if _, err := s.reconcile(&next, data, scan, true); err != nil {
		return relinked{}, apperrors.NewApplicationError(mappings.FolderSyncRelinkError, nil)
	}
	for _, note := range data.Notes {
		old, existed := notes[note.ID]
		switch {
		case !existed:
			result.notes[note.ID] = true
		case old.Body != note.Body:
			result.edited[note.ID] = edited{before: old, body: note.Body}
		}
	}
	byID := map[string]domain.Notebook{}
	for _, book := range data.Notebooks {
		byID[book.ID] = book
	}
	for _, book := range data.Notebooks {
		if !books[book.ID] {
			result.books = append(result.books, book.ID)
			names := []string{}
			for _, id := range parents(byID, book.ID) {
				if id == req.NotebookID {
					break
				}
				names = append([]string{byID[id].Name}, names...)
			}
			result.preview.Subfolders = append(result.preview.Subfolders, strings.Join(names, "/"))
		}
	}
	slices.Sort(result.preview.Subfolders)
	next.State, next.LastError = StateActive, ""
	result.binding = next
	result.preview.Created, result.preview.Updated = len(log.created), len(log.previous)
	result.preview.Edited, result.preview.Imported = len(result.edited), len(result.notes)
	result.preview.Conflicts = next.Conflicts
	return result, nil
}

func (s *Service) CheckRelink(req RelinkRequest) (RelinkPreview, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := s.library.GetLibrary(context.Background())
	if err != nil {
		return RelinkPreview{}, err
	}
	copied := data.Clone()
	files := s.files
	log := &journal{Files: files, dry: true}
	s.files = log
	defer func() { s.files = files }()
	result, err := s.apply(copied, req, log)
	return result.preview, err
}

func (s *Service) Relink(req RelinkRequest, commit LinkCommit) (LinkResult, error) {
	s.mu.Lock()
	result, err := s.relink(req, commit)
	onImport, onState := s.onImport, s.onState
	s.mu.Unlock()
	if err == nil {
		if onImport != nil {
			onImport()
		}
		if onState != nil {
			onState()
		}
	}
	return result, err
}

func (s *Service) relink(req RelinkRequest, commit LinkCommit) (LinkResult, error) {
	files := s.files
	log := &journal{Files: files}
	var change relinked
	s.files = log
	err := libraryRepo.Apply(context.Background(), s.library, func(data *domain.Library) (bool, error) {
		var err error
		change, err = s.apply(data, req, log)
		if err != nil {
			return false, err
		}
		return len(change.notes)+len(change.edited)+len(change.books) > 0, nil
	})
	s.files = files
	if err != nil {
		log.undo()
		return LinkResult{}, err
	}
	revert := func(cause error) (LinkResult, error) {
		log.undo()
		if err := libraryRepo.Apply(context.Background(), s.library, func(data *domain.Library) (bool, error) { return true, change.remove(data) }); err != nil {
			return LinkResult{}, errors.Join(cause, apperrors.NewApplicationError(mappings.FolderSyncRestoreError, nil))
		}
		return LinkResult{}, cause
	}
	undo := func() {}
	if commit != nil {
		if undo, err = commit(change.books); err != nil {
			return revert(err)
		}
	}
	next := slices.Clone(s.bindings)
	index := slices.IndexFunc(next, func(b Binding) bool { return b.NotebookID == req.NotebookID })
	next[index] = change.binding
	if err := files.WriteConfig(next); err != nil {
		undo()
		return revert(apperrors.NewApplicationError(mappings.FolderSyncSaveLinkError, nil))
	}
	s.bindings = next
	s.dirty = false
	delete(s.missed, req.NotebookID)
	return LinkResult{NotebookID: req.NotebookID, Created: change.books, Imported: len(change.notes), Conflicts: change.binding.Conflicts}, nil
}
