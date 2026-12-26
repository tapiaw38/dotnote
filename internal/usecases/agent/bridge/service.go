package bridge

import (
	"cmp"
	"context"
	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/datasources/templates"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/utils"
	"slices"
	"strings"
	"sync"
	"time"

	"dotnote/internal/domain"
	"dotnote/internal/platform/search"
	"dotnote/internal/usecases/agent/core"

	"github.com/google/uuid"
)

const maxPending = 30
const versionTTL = 10 * time.Minute

type (
	Settings = domain.AgentSettings

	TemplateOutputData struct {
		ID                string         `json:"id"`
		Title             string         `json:"title"`
		Body              string         `json:"body"`
		Category          string         `json:"category,omitempty"`
		Status            string         `json:"status,omitempty"`
		Meta              map[string]any `json:"meta,omitempty"`
		AgentInstructions string         `json:"agentInstructions,omitempty"`
	}

	NotebookOutputData struct {
		ID       string  `json:"id"`
		Name     string  `json:"name"`
		ParentID *string `json:"parentId"`
	}
)
type SettingsStore interface {
	Load() (Settings, error)
	Save(Settings) error
}
type Library interface {
	Load() (*domain.Library, error)
	Update(func(*domain.Library) error) error
}
type NoteSnapshot struct {
	ID         string  `json:"id"`
	Title      string  `json:"title"`
	Body       string  `json:"body"`
	NotebookID *string `json:"notebookId"`
	UpdatedAt  float64 `json:"updatedAt"`
	Status     string  `json:"status"`
}
type Proposal struct {
	ID         string        `json:"id"`
	NotebookID string        `json:"notebookId"`
	NoteID     string        `json:"noteId,omitempty"`
	Title      string        `json:"title"`
	Kind       string        `json:"kind"`
	Before     string        `json:"before"`
	After      string        `json:"after"`
	TemplateID string        `json:"templateId,omitempty"`
	Expected   *NoteSnapshot `json:"expected,omitempty"`
	Name       string        `json:"name"`
	SessionID  string        `json:"sessionId"`
	CreatedAt  int64         `json:"createdAt"`
	Busy       bool          `json:"busy"`
	Link       *FolderLink   `json:"link,omitempty"`
}
type Client struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Project     string `json:"project"`
	ConnectedAt int64  `json:"connectedAt"`
}
type Activity struct {
	Name      string  `json:"name"`
	Type      string  `json:"type"`
	NoteID    *string `json:"noteId"`
	SessionID string  `json:"sessionId"`
	At        int64   `json:"at"`
}
type State struct {
	Enabled         bool       `json:"enabled"`
	SocketPath      string     `json:"socketPath"`
	Books           []string   `json:"books"`
	Writes          bool       `json:"writes"`
	DirectWrite     bool       `json:"directWrite"`
	RestoreOnLaunch bool       `json:"restoreOnLaunch"`
	Clients         []Client   `json:"clients"`
	Pending         []Proposal `json:"pending"`
	Activity        []Activity `json:"activity"`
	ConnectionSound bool       `json:"connectionSound"`
	ProposalSound   bool       `json:"proposalSound"`
}
type version struct {
	ID       string
	Expires  time.Time
	Snapshot NoteSnapshot
}
type session struct {
	Client       Client
	Versions     map[string]version
	VersionOrder []string
}
type NoteSynchronizer interface {
	SyncNote(noteID string, expectedUpdatedAt float64, authorize func() bool) (string, error)
}

type Service struct {
	mu           sync.Mutex
	library      Library
	synchronizer NoteSynchronizer
	outline      func(string) []core.Section
	linker       FolderLinker
	outcomes     map[string]outcome
	outcomeOrder []string
	sounds       Sounds
	seen         map[presence]time.Time

	lastConnectionSound time.Time
	lastProposalSound   time.Time
	settings            SettingsStore
	socketPath          string
	settingsValue       Settings
	scope               map[string]bool
	writes              bool
	directWrite         bool
	sessions            map[string]*session
	pending             map[string]*Proposal
	activity            []Activity
	onState             func(State)
	onLibrary           func()
	now                 func() time.Time
}

func New(library Library, settings SettingsStore, socketPath string) *Service {
	stored, _ := settings.Load()
	return &Service{library: library, settings: settings, socketPath: socketPath, settingsValue: stored, directWrite: stored.DirectWrite, scope: map[string]bool{}, sessions: map[string]*session{}, pending: map[string]*Proposal{}, outcomes: map[string]outcome{}, seen: map[presence]time.Time{}, onState: func(State) {}, now: time.Now}
}
func (s *Service) WithClock(now func() time.Time) { s.mu.Lock(); defer s.mu.Unlock(); s.now = now }
func (s *Service) SetListener(fn func(State)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if fn == nil {
		fn = func(State) {}
	}
	s.onState = fn
}

func (s *Service) SetLibraryListener(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onLibrary = fn
}
func (s *Service) Get() State { s.mu.Lock(); defer s.mu.Unlock(); return s.stateLocked() }
func (s *Service) stateLocked() State {
	books := make([]string, 0, len(s.scope))
	for id := range s.scope {
		books = append(books, id)
	}
	clients := []Client{}
	for _, x := range s.sessions {
		if x.Client.Name != "" {
			clients = append(clients, x.Client)
		}
	}
	pending := make([]Proposal, 0, len(s.pending))
	for _, p := range s.pending {
		pending = append(pending, *p)
	}
	slices.Sort(books)
	slices.SortFunc(clients, func(a, b Client) int {
		return cmp.Or(cmp.Compare(a.ConnectedAt, b.ConnectedAt), cmp.Compare(a.ID, b.ID))
	})
	slices.SortFunc(pending, func(a, b Proposal) int {
		return cmp.Or(cmp.Compare(a.CreatedAt, b.CreatedAt), cmp.Compare(a.ID, b.ID))
	})
	activity := append([]Activity(nil), s.activity...)
	if len(activity) > 200 {
		activity = activity[:200]
	}
	writes := s.writes
	if !s.enabledLocked() && s.settingsValue.Enabled {
		books, writes = slices.Clone(s.settingsValue.Books), s.settingsValue.Writes
	}
	return State{Enabled: s.enabledLocked(), SocketPath: s.socketPath, Books: books, Writes: writes, DirectWrite: s.directWrite, RestoreOnLaunch: s.settingsValue.RestoreOnLaunch, Clients: clients, Pending: pending, Activity: activity, ConnectionSound: !s.settingsValue.MuteConnectionSound, ProposalSound: !s.settingsValue.MuteProposalSound}
}
func (s *Service) Configure(enabled bool, books []string, writes bool, restore *bool, direct ...bool) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	nextRestore := s.settingsValue.RestoreOnLaunch
	if restore != nil {
		nextRestore = *restore
	}
	nextDirect := s.settingsValue.DirectWrite
	if len(direct) > 0 {
		nextDirect = direct[0]
	}
	if enabled {
		if len(books) == 0 || len(books) > 100 {
			return s.stateLocked(), apperrors.NewApplicationError(mappings.AgentBooksInvalidError, nil)
		}
		lib, err := s.library.Load()
		if err != nil {
			return s.stateLocked(), err
		}
		valid := map[string]bool{}
		for _, b := range lib.Notebooks {
			valid[b.ID] = true
		}
		seen := map[string]bool{}
		for _, id := range books {
			if !valid[id] {
				return s.stateLocked(), apperrors.NewApplicationError(mappings.AgentBooksInvalidError, nil)
			}
			seen[id] = true
		}
		unique := make([]string, 0, len(seen))
		for _, id := range books {
			if seen[id] {
				unique = append(unique, id)
				delete(seen, id)
			}
		}
		books = unique
	}
	stored := Settings{RestoreOnLaunch: nextRestore, Enabled: enabled, Books: append([]string(nil), books...), Writes: writes, DirectWrite: nextDirect}
	if !nextRestore {
		stored = Settings{RestoreOnLaunch: false, DirectWrite: nextDirect}
	}
	stored.MuteConnectionSound = s.settingsValue.MuteConnectionSound
	stored.MuteProposalSound = s.settingsValue.MuteProposalSound
	if err := s.settings.Save(stored); err != nil {
		return s.stateLocked(), apperrors.NewApplicationError(mappings.AgentStartupInternalError, nil)
	}
	s.settingsValue = stored
	s.directWrite = nextDirect
	if !enabled {
		s.revokeLocked()
		return s.stateLocked(), nil
	}
	s.scope = map[string]bool{}
	for _, id := range books {
		s.scope[id] = true
	}
	s.writes = writes
	return s.stateLocked(), nil
}
func (s *Service) RestoreSaved() (State, error) {
	s.mu.Lock()
	saved := s.settingsValue
	s.mu.Unlock()
	if !saved.RestoreOnLaunch || !saved.Enabled {
		return s.Get(), nil
	}
	lib, err := s.library.Load()
	if err != nil {
		return s.Get(), err
	}
	valid := map[string]bool{}
	for _, b := range lib.Notebooks {
		valid[b.ID] = true
	}
	books := []string{}
	for _, id := range saved.Books {
		if valid[id] && !slices.Contains(books, id) {
			books = append(books, id)
		}
	}
	if len(books) == 0 {
		saved.Enabled = false
		saved.Books = []string{}
		saved.Writes = false
		if err = s.settings.Save(saved); err != nil {
			return s.Get(), err
		}
		s.mu.Lock()
		s.settingsValue = saved
		s.mu.Unlock()
		return s.Get(), nil
	}
	restore := true
	return s.Configure(true, books, saved.Writes, &restore, saved.DirectWrite)
}
func (s *Service) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.disconnectLocked()
}
func (s *Service) Suspend() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.revokeLocked()
}
func (s *Service) revokeLocked() {
	s.scope = map[string]bool{}
	s.writes = false
	s.disconnectLocked()
}
func (s *Service) disconnectLocked() {
	s.sessions = map[string]*session{}
	s.pending = map[string]*Proposal{}
}
func (s *Service) NewSession() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := uuid.NewString()
	s.sessions[id] = &session{Client: Client{ID: id}, Versions: map[string]version{}, VersionOrder: []string{}}
	return id
}
func (s *Service) DropSession(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c := s.sessions[id]; c != nil {
		delete(s.sessions, id)
		if c.Client.Name != "" {
			s.seenLocked(presence{c.Client.Name, c.Client.Project}, s.now())
			s.recordLocked(c.Client.Name, "disconnected", "", id)
		}
	}
}
func (s *Service) SetNoteSynchronizer(synchronizer NoteSynchronizer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.synchronizer = synchronizer
}

func (s *Service) SetOutliner(outline func(string) []core.Section) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.outline = outline
}

func (s *Service) Dispatch(sessionID, tool string, input map[string]any) (any, error) {
	if tool == "sync_note" {
		return s.syncNote(sessionID, input)
	}
	if tool == "propose_link_folder" {
		return s.proposeLink(sessionID, input)
	}
	var bound []string
	if linker := s.folderLinker(); tool == "list_notebooks" && linker != nil {
		bound = linker.LinkedNotebooks()
	}
	var wrote func()
	defer func() {
		if wrote != nil {
			wrote()
		}
	}()
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.enabledLocked() {
		return nil, apperrors.NewApplicationError(mappings.AgentAccessForbiddenError, nil)
	}
	client := s.sessions[sessionID]
	if client == nil {
		return nil, apperrors.NewApplicationError(mappings.AgentSessionInvalidError, nil)
	}
	if tool == "hello" {
		if client.Client.Name != "" {
			return nil, apperrors.NewApplicationError(mappings.AgentSessionConflictError, nil)
		}
		client.Client.Name = clean(input["name"])
		if client.Client.Name == "" {
			client.Client.Name = "MCP client"
		}
		client.Client.Project = clean(input["project"])
		client.Client.ConnectedAt = s.now().UnixMilli()
		s.recordLocked(client.Client.Name, "connected", "", sessionID)
		s.connectedLocked(sessionID, client.Client)
		return map[string]any{"ready": true, "directWrite": s.directWriteLocked()}, nil
	}
	if client.Client.Name == "" {
		return nil, apperrors.NewApplicationError(mappings.AgentSessionInvalidError, nil)
	}
	if tool == "list_templates" {
		catalog := builtinTemplates()
		out := make([]TemplateOutputData, len(catalog))
		for i, t := range catalog {
			body, instructions := t.SplitAgentInstructions()
			out[i] = TemplateOutputData{
				ID:                t.ID,
				Title:             t.Title,
				Body:              body,
				Category:          t.Category,
				Status:            t.Status,
				Meta:              t.Meta,
				AgentInstructions: instructions,
			}
		}
		return map[string]any{"templates": out}, nil
	}
	if tool == "proposal_status" {
		return s.proposalStatusLocked(sessionID, input)
	}
	lib, err := s.library.Load()
	if err != nil {
		return nil, err
	}
	switch tool {
	case "list_notebooks":
		books := []NotebookOutputData{}
		for _, b := range lib.Notebooks {
			if s.scope[b.ID] {
				parent := b.ParentID
				if parent != nil && !s.scope[*parent] {
					parent = nil
				}
				books = append(books, NotebookOutputData{ID: b.ID, Name: b.Name, ParentID: parent})
			}
		}
		return map[string]any{"notebooks": books, "proposalsEnabled": s.writes, "linkedNotebookIds": s.linkedLocked(lib, bound)}, nil
	case "search_notes":
		result, err := s.search(lib, input)
		if err != nil {
			return nil, err
		}
		s.recordLocked(client.Client.Name, "searched", "", sessionID)
		return map[string]any{"notes": result}, nil
	case "read_note":
		result, err := s.read(lib, client, input)
		if err != nil {
			return nil, err
		}
		s.recordLocked(client.Client.Name, "read", result["id"].(string), sessionID)
		return result, nil
	case "create_note", "update_note", "move_note", "trash_note", "set_note_tags", "set_note_status":
		if !s.directWriteLocked() {
			return nil, apperrors.NewApplicationError(mappings.AgentDirectWriteForbiddenError, nil)
		}
		result, err := s.directWriteTool(lib, client, tool, input)
		if err != nil {
			return nil, err
		}
		s.recordLocked(client.Client.Name, "write", directNoteID(result), sessionID)
		wrote = s.onLibrary
		return result, nil
	case "propose_create_note", "propose_patch_note", "propose_set_note_status", "propose_set_task_checked":
		if !s.writes {
			return nil, apperrors.NewApplicationError(mappings.AgentAccessLockedError, nil)
		}
		if len(s.pending) >= maxPending {
			return nil, apperrors.NewApplicationError(mappings.AgentQueueConflictError, nil)
		}
		proposal, err := s.propose(lib, client, tool, input)
		if err != nil {
			return nil, err
		}
		proposal.ID = uuid.NewString()
		proposal.Name = client.Client.Name
		proposal.SessionID = sessionID
		proposal.CreatedAt = s.now().UnixMilli()
		s.pending[proposal.ID] = proposal
		s.proposedLocked()
		s.recordLocked(client.Client.Name, "proposed", proposal.NoteID, sessionID)
		return map[string]any{"proposalId": proposal.ID, "status": "pending", "message": "The user must review and accept this proposal in Dotnote. No note was changed."}, nil
	default:
		return nil, apperrors.NewApplicationError(mappings.AgentToolInvalidError, nil)
	}
}
func (s *Service) enabledLocked() bool { return len(s.scope) > 0 }
func (s *Service) directWriteLocked() bool {
	return Settings{Enabled: s.enabledLocked(), Writes: s.writes, DirectWrite: s.directWrite}.AllowsDirectWrite()
}
func (s *Service) search(lib *domain.Library, input map[string]any) ([]map[string]any, error) {
	query, queryOK := input["query"].(string)
	if _, exists := input["query"]; exists && !queryOK {
		return nil, apperrors.NewApplicationError(mappings.AgentQueryInvalidError, nil)
	}
	if core.Len(query) > 512 {
		return nil, apperrors.NewApplicationError(mappings.AgentQueryInvalidError, nil)
	}
	limit := 20
	if v, ok := input["limit"]; ok {
		n, ok := number(v)
		if !ok || n < 1 || n > 40 {
			return nil, apperrors.NewApplicationError(mappings.AgentLimitInvalidError, nil)
		}
		limit = n
	}
	var book *string
	if v, ok := input["notebookId"]; ok && v != nil {
		id, ok := v.(string)
		if !ok || !s.scope[id] {
			return nil, apperrors.NewApplicationError(mappings.AgentScopeNotFoundError, nil)
		}
		book = &id
	}
	filtered := &domain.Library{}
	for _, b := range lib.Notebooks {
		if s.scope[b.ID] {
			filtered.Notebooks = append(filtered.Notebooks, b)
		}
	}
	for _, n := range lib.Notes {
		if n.NotebookID != nil && s.scope[*n.NotebookID] && (book == nil || *n.NotebookID == *book) {
			filtered.Notes = append(filtered.Notes, n)
		}
	}
	notes := search.VisibleNotes(filtered, search.Options{NotebookID: book, Search: query, Order: "updated-desc"})
	if len(notes) > limit {
		notes = notes[:limit]
	}
	out := make([]map[string]any, 0, len(notes))
	for _, n := range notes {
		out = append(out, map[string]any{"id": n.ID, "uri": "dotnote:" + n.ID, "title": n.Title, "notebookId": n.NotebookID, "status": n.Status, "tags": n.Tags, "updatedAt": n.UpdatedAt, "excerpt": jsSlice(n.Body, 200)})
	}
	return out, nil
}
func (s *Service) read(lib *domain.Library, c *session, input map[string]any) (map[string]any, error) {
	ref, ok := input["noteId"].(string)
	if !ok || core.Len(ref) > 8192 {
		return nil, apperrors.NewApplicationError(mappings.AgentNoteReferenceInvalidError, nil)
	}
	link, parsed := core.ParseNoteReference(ref)
	id := strings.TrimSpace(ref)
	if parsed {
		id = link.ID
	}
	var note *domain.Note
	for i := range lib.Notes {
		n := &lib.Notes[i]
		if n.ID == id && n.DeletedAt == nil && n.NotebookID != nil && s.scope[*n.NotebookID] {
			note = n
			break
		}
	}
	if note == nil {
		return nil, apperrors.NewApplicationError(mappings.AgentNoteNotFoundError, nil)
	}
	if core.Len(note.Body) > core.MaxBody {
		return nil, apperrors.NewApplicationError(mappings.AgentNoteSizeInvalidError, nil)
	}
	snap := snapshot(note)
	token := uuid.NewString()
	if _, exists := c.Versions[note.ID]; !exists {
		c.VersionOrder = append(c.VersionOrder, note.ID)
	}
	c.Versions[note.ID] = version{ID: token, Expires: s.now().Add(versionTTL), Snapshot: snap}
	for len(c.Versions) > 30 && len(c.VersionOrder) > 0 {
		oldest := c.VersionOrder[0]
		c.VersionOrder = c.VersionOrder[1:]
		delete(c.Versions, oldest)
	}
	result := map[string]any{"id": note.ID, "title": note.Title, "body": note.Body, "notebookId": note.NotebookID, "updatedAt": note.UpdatedAt, "status": note.Status, "uri": "dotnote:" + note.ID, "version": token, "tags": note.Tags}
	if parsed && link.Anchor != "" {
		var headings []core.Section
		if s.outline != nil {
			headings = s.outline(note.Body)
		}
		fragment, err := core.ResolveFragment(note.Body, link.Anchor, headings)
		if err != nil {
			return nil, err
		}
		result["fragment"] = fragment
	}
	if note.SourceTemplateID != nil {
		for _, template := range builtinTemplates() {
			if template.ID == *note.SourceTemplateID {
				result["sourceTemplate"] = template
				break
			}
		}
	}
	return result, nil
}
func (s *Service) propose(lib *domain.Library, c *session, tool string, input map[string]any) (*Proposal, error) {
	if tool == "propose_create_note" {
		notebook, _ := input["notebookId"].(string)
		title, _ := input["title"].(string)
		body, bodyOK := input["body"].(string)
		template, _ := input["templateId"].(string)
		if !s.scope[notebook] || !hasBook(lib, notebook) {
			return nil, apperrors.NewApplicationError(mappings.AgentScopeNotFoundError, nil)
		}
		if strings.TrimSpace(title) == "" || core.Len(title) > 180 || !bodyOK || core.Len(body) > core.MaxBody {
			return nil, apperrors.NewApplicationError(mappings.AgentNoteTextInvalidError, nil)
		}
		if template != "" && !isBuiltin(template) {
			return nil, apperrors.NewApplicationError(mappings.AgentTemplateNotFoundError, nil)
		}
		return &Proposal{NotebookID: notebook, Title: strings.TrimSpace(title), Kind: "create", After: body, TemplateID: template}, nil
	}
	ref, isString := input["noteId"].(string)
	if !isString || core.Len(ref) > 8192 {
		return nil, apperrors.NewApplicationError(mappings.AgentNoteReferenceInvalidError, nil)
	}
	link, ok := core.ParseNoteReference(ref)
	id := strings.TrimSpace(ref)
	if ok {
		id = link.ID
	}
	var note *domain.Note
	for i := range lib.Notes {
		n := &lib.Notes[i]
		if n.ID == id && n.DeletedAt == nil && n.NotebookID != nil && s.scope[*n.NotebookID] {
			note = n
			break
		}
	}
	if note == nil {
		return nil, apperrors.NewApplicationError(mappings.AgentNoteNotFoundError, nil)
	}
	versionID, _ := input["version"].(string)
	entry, exists := c.Versions[id]
	if !exists || entry.ID != versionID || s.now().After(entry.Expires) || !sameSnapshot(entry.Snapshot, note) {
		return nil, apperrors.NewApplicationError(mappings.AgentProposalVersionConflictError, nil)
	}
	base := &Proposal{NotebookID: *note.NotebookID, NoteID: id, Title: note.Title, Expected: &entry.Snapshot}
	switch tool {
	case "propose_patch_note":
		raw, _ := input["edits"].([]any)
		edits := []core.Edit{}
		for _, v := range raw {
			m, _ := v.(map[string]any)
			old, o := m["oldText"].(string)
			next, n := m["newText"].(string)
			if !o || !n {
				return nil, core.ErrReplacement
			}
			edits = append(edits, core.Edit{OldText: old, NewText: next})
		}
		after, err := core.ExactPatch(note.Body, edits)
		if err != nil {
			return nil, err
		}
		base.Kind = "patch"
		base.Before = note.Body
		base.After = after
	case "propose_set_note_status":
		status, _ := input["status"].(string)
		if !domain.NoteStatus(status).Valid() {
			return nil, apperrors.NewApplicationError(mappings.NoteStatusInvalidError, nil).WithMessage("Invalid note status.")
		}
		if string(note.Status) == status {
			return nil, apperrors.NewApplicationError(mappings.AgentSameStatusConflictError, nil)
		}
		base.Kind = "status"
		base.Before = string(note.Status)
		base.After = status
	case "propose_set_task_checked":
		line, ok := number(input["line"])
		checked, cok := input["checked"].(bool)
		if !ok || !cok {
			return nil, core.ErrTaskArguments
		}
		after, err := core.SetTaskChecked(note.Body, line, checked)
		if err != nil {
			return nil, err
		}
		base.Kind = "patch"
		base.Before = note.Body
		base.After = after
	default:
		return nil, apperrors.NewApplicationError(mappings.AgentProposalToolInvalidError, nil)
	}
	return base, nil
}
func (s *Service) Review(id string) (Proposal, error) {
	s.mu.Lock()
	p := s.pending[id]
	if p == nil || !s.writes || !s.scope[p.NotebookID] {
		s.mu.Unlock()
		return Proposal{}, apperrors.NewApplicationError(mappings.AgentProposalNotFoundError, nil)
	}
	copy := *p
	s.mu.Unlock()
	if copy.Link != nil {
		return s.reviewLink(copy)
	}
	return copy, nil
}
func (s *Service) Claim(id string) (Proposal, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.pending[id]
	if p == nil || !s.writes || !s.scope[p.NotebookID] {
		return Proposal{}, apperrors.NewApplicationError(mappings.AgentProposalNotFoundError, nil)
	}
	if p.Busy {
		return Proposal{}, apperrors.NewApplicationError(mappings.AgentProposalConflictError, nil)
	}
	if p.Link != nil {
		return Proposal{}, apperrors.NewApplicationError(mappings.AgentLinkReviewInvalidError, nil)
	}
	if p.Expected != nil {
		lib, err := s.library.Load()
		if err != nil {
			return Proposal{}, err
		}
		var note *domain.Note
		for i := range lib.Notes {
			if lib.Notes[i].ID == p.NoteID {
				note = &lib.Notes[i]
				break
			}
		}
		if !sameSnapshot(*p.Expected, note) {
			return Proposal{}, apperrors.NewApplicationError(mappings.AgentProposalVersionConflictError, nil)
		}
	}
	p.Busy = true
	return *p, nil
}
func (s *Service) Finish(id, outcomeName, noteID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.pending[id]
	if p == nil {
		return nil
	}
	if p.Link != nil && (outcomeName != "rejected" || p.Busy) {
		return apperrors.NewApplicationError(mappings.AgentLinkDecisionInvalidError, nil)
	}
	if outcomeName == "retry" {
		p.Busy = false
		return nil
	}
	if outcomeName == "accepted" && !p.Busy {
		return apperrors.NewApplicationError(mappings.AgentReviewInvalidError, nil)
	}
	if outcomeName != "accepted" && outcomeName != "rejected" {
		return apperrors.NewApplicationError(mappings.AgentDecisionInvalidError, nil)
	}
	delete(s.pending, id)
	if noteID == "" {
		noteID = p.NoteID
	}
	s.rememberLocked(id, outcomeOf(p, outcomeName, noteID))
	s.recordLocked(p.Name, outcomeName, noteID, p.SessionID)
	return nil
}
func outcomeOf(p *Proposal, decision, noteID string) outcome {
	status := "rejected"
	if decision == "accepted" {
		status = "approved"
	}
	return outcome{sessionID: p.SessionID, status: status, noteID: noteID}
}
func (s *Service) recordLocked(name, kind, noteID, sessionID string) {
	var id *string
	if noteID != "" {
		copy := noteID
		id = &copy
	}
	s.activity = append([]Activity{{Name: name, Type: kind, NoteID: id, SessionID: sessionID, At: s.now().UnixMilli()}}, s.activity...)
	if len(s.activity) > 200 {
		s.activity = s.activity[:200]
	}
}
func (s *Service) Emit() {
	s.mu.Lock()
	state, fn := s.stateLocked(), s.onState
	s.mu.Unlock()
	fn(state)
}
func snapshot(n *domain.Note) NoteSnapshot {
	var notebookID *string
	if n.NotebookID != nil {
		value := *n.NotebookID
		notebookID = &value
	}
	return NoteSnapshot{ID: n.ID, Title: n.Title, Body: n.Body, NotebookID: notebookID, UpdatedAt: n.UpdatedAt, Status: string(n.Status)}
}
func sameSnapshot(a NoteSnapshot, n *domain.Note) bool {
	return n != nil && n.DeletedAt == nil && n.ID == a.ID && n.Title == a.Title && n.Body == a.Body && utils.SameValue(n.NotebookID, a.NotebookID) && n.UpdatedAt == a.UpdatedAt && string(n.Status) == a.Status
}
func hasBook(l *domain.Library, id string) bool {
	for _, b := range l.Notebooks {
		if b.ID == id {
			return true
		}
	}
	return false
}
func clean(v any) string {
	s, _ := v.(string)
	out := []rune{}
	for _, r := range s {
		if r >= 32 && r != 127 && len(out) < 60 {
			out = append(out, r)
		}
	}
	return strings.TrimSpace(string(out))
}
func number(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int64:
		return int(n), true
	case float64:
		if n == float64(int(n)) {
			return int(n), true
		}
	}
	return 0, false
}
func jsSlice(v string, n int) string {
	if core.Len(v) <= n {
		return v
	}
	count := 0
	for i, r := range v {
		count += 1
		if r > 0xffff {
			count++
		}
		if count > n {
			return v[:i]
		}
	}
	return v
}
func builtinTemplates() []domain.Template { return templates.BuiltinTemplates() }
func isBuiltin(id string) bool {
	for _, t := range builtinTemplates() {
		if t.ID == id {
			return true
		}
	}
	return false
}

type repositoryLibrary struct{ repository libraryRepo.Repository }

func NewLibrary(repository libraryRepo.Repository) Library {
	return repositoryLibrary{repository: repository}
}

func (l repositoryLibrary) Load() (*domain.Library, error) {
	return l.repository.GetLibrary(context.Background())
}

func (l repositoryLibrary) Update(change func(*domain.Library) error) error {
	return libraryRepo.Apply(context.Background(), l.repository, func(lib *domain.Library) (bool, error) {
		return true, change(lib)
	})
}
