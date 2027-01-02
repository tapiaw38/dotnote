package bridge

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"testing"

	"dotnote/internal/adapters/datasources/agentproposals"
	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

type memoryProposalStore struct {
	data       []byte
	cleared    bool
	clearCount int
	loadCount  int
	loadErr    error
	saveErr    error
}

func (s *memoryProposalStore) Load() ([]byte, error) {
	s.loadCount++
	if s.data == nil && s.loadErr == nil {
		return nil, os.ErrNotExist
	}
	return s.data, s.loadErr
}
func (s *memoryProposalStore) Save(data []byte) error {
	if s.saveErr != nil {
		return s.saveErr
	}
	s.data = append([]byte(nil), data...)
	s.cleared = false
	return nil
}
func (s *memoryProposalStore) Clear() error {
	s.clearCount++
	s.data = nil
	s.cleared = true
	return nil
}

func TestPendingNoteProposalSurvivesServiceRestart(t *testing.T) {
	fixture := newAgentFixture(t, domain.Note{ID: "note", Title: "Note", Body: "before", Status: domain.NoteStatusActive, UpdatedAt: 1})
	storage := &memoryProposalStore{}
	fixture.svc.SetProposalStore(storage)
	fixture.configure(true, false)
	fixture.connect()
	read := fixture.call("read_note", map[string]any{"noteId": "note"})
	proposal := fixture.call("propose_patch_note", map[string]any{
		"noteId":  "note",
		"version": read["version"],
		"edits":   []any{map[string]any{"oldText": "before", "newText": "after"}},
	})
	proposalID := proposal["proposalId"].(string)
	require.NotEmpty(t, storage.data)

	restarted := New(fixture.lib, fixture.settings, "")
	restarted.SetProposalStore(storage)
	_, err := restarted.Configure(true, []string{"shared", "second"}, true, nil)
	require.NoError(t, err)
	loaded, err := restarted.Review(proposalID)
	require.NoError(t, err)
	require.Equal(t, "after", loaded.After)
	require.NoError(t, restarted.Reject(proposalID))
	require.Empty(t, storage.data)
}

func TestAcceptProposalAfterRestartWithRealStore(t *testing.T) {
	fixture := newAgentFixture(t, domain.Note{ID: "note", Title: "Note", Body: "before", Status: domain.NoteStatusActive, UpdatedAt: 1})
	store := agentproposals.New(t.TempDir())
	fixture.svc.SetProposalStore(store)
	fixture.configure(true, false)
	fixture.connect()
	read := fixture.call("read_note", map[string]any{"noteId": "note"})
	proposal := fixture.call("propose_patch_note", map[string]any{
		"noteId":  "note",
		"version": read["version"],
		"edits":   []any{map[string]any{"oldText": "before", "newText": "after"}},
	})
	proposalID := proposal["proposalId"].(string)

	restarted := New(fixture.lib, fixture.settings, "")
	restarted.SetProposalStore(store)
	_, err := restarted.Configure(true, []string{"shared", "second"}, true, nil)
	require.NoError(t, err)
	_, err = restarted.Accept(proposalID)
	require.NoError(t, err)
	require.Equal(t, "after", fixture.lib.data.Notes[0].Body)
	_, err = store.Load()
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestNotebookProposalSurvivesBridgeConfiguration(t *testing.T) {
	fixture := newAgentFixture(t)
	store := &memoryProposalStore{}
	fixture.svc.SetProposalStore(store)
	fixture.configure(true, false)
	fixture.connect()
	result := fixture.call("propose_create_notebook", map[string]any{"parentNotebookId": "shared", "name": "Notes"})
	proposalID := result["proposalId"].(string)
	_, err := fixture.svc.Configure(true, []string{"shared", "second"}, true, nil, true)
	require.NoError(t, err)
	require.Contains(t, proposalIDs(fixture.svc.Get().Pending), proposalID)
	require.Equal(t, 1, store.loadCount)
}

func TestProposalInUnsharedNotebookCannotBeAccepted(t *testing.T) {
	fixture := newAgentFixture(t, domain.Note{ID: "note", Title: "Note", Body: "before", Status: domain.NoteStatusActive, UpdatedAt: 1})
	fixture.svc.SetProposalStore(&memoryProposalStore{})
	fixture.configure(true, false)
	fixture.connect()
	read := fixture.call("read_note", map[string]any{"noteId": "note"})
	proposal := fixture.call("propose_patch_note", map[string]any{
		"noteId":  "note",
		"version": read["version"],
		"edits":   []any{map[string]any{"oldText": "before", "newText": "after"}},
	})
	proposalID := proposal["proposalId"].(string)
	_, err := fixture.svc.Configure(true, []string{"second"}, true, nil)
	require.NoError(t, err)
	_, err = fixture.svc.Accept(proposalID)
	require.Error(t, err)
	require.Equal(t, "before", fixture.lib.data.Notes[0].Body)
	require.Contains(t, proposalIDs(fixture.svc.Get().Pending), proposalID)
}

func proposalIDs(proposals []Proposal) []string {
	ids := make([]string, len(proposals))
	for index, proposal := range proposals {
		ids[index] = proposal.ID
	}
	return ids
}

func TestProposalStoreReadErrorsDoNotClearFile(t *testing.T) {
	store := &memoryProposalStore{data: []byte("preserve"), loadErr: errors.New("permission denied")}
	service := New(&testLibrary{}, &testSettings{}, "")
	service.SetProposalStore(store)
	require.Empty(t, service.pending)
	require.Zero(t, store.clearCount)
	require.Equal(t, []byte("preserve"), store.data)
}

func TestProposalSaveErrorIsLoggedWithoutSensitiveValues(t *testing.T) {
	fixture := newAgentFixture(t)
	store := &memoryProposalStore{saveErr: errors.New("cannot write /private/profile; secret note text")}
	fixture.svc.SetProposalStore(store)
	fixture.configure(true, false)
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	fixture.connect()
	fixture.call("propose_create_note", map[string]any{"notebookId": "shared", "title": "Private", "body": "secret note text"})
	require.Len(t, fixture.svc.Get().Pending, 1)
	require.Contains(t, output.String(), "agent proposal storage operation failed")
	require.NotContains(t, output.String(), "/private/profile")
	require.NotContains(t, output.String(), "secret note text")
}

func TestRestartedProposalStillRejectsAChangedNote(t *testing.T) {
	fixture := newAgentFixture(t, domain.Note{ID: "note", Title: "Note", Body: "before", Status: domain.NoteStatusActive, UpdatedAt: 1})
	storage := &memoryProposalStore{}
	fixture.svc.SetProposalStore(storage)
	fixture.configure(true, false)
	fixture.connect()
	read := fixture.call("read_note", map[string]any{"noteId": "note"})
	proposal := fixture.call("propose_patch_note", map[string]any{
		"noteId":  "note",
		"version": read["version"],
		"edits":   []any{map[string]any{"oldText": "before", "newText": "after"}},
	})
	proposalID := proposal["proposalId"].(string)
	fixture.lib.data.Notes[0].Body = "external"

	restarted := New(fixture.lib, fixture.settings, "")
	restarted.SetProposalStore(storage)
	_, err := restarted.Configure(true, []string{"shared", "second"}, true, nil)
	require.NoError(t, err)
	_, err = restarted.Accept(proposalID)
	require.Error(t, err)
	require.Equal(t, "external", fixture.lib.data.Notes[0].Body)
	require.NotEmpty(t, restarted.Get().Pending)
}

func TestRestoreDropsInvalidAndLinkProposals(t *testing.T) {
	valid := Proposal{ID: "valid", NotebookID: "shared", Title: "N", Kind: "create", After: "body", Name: "agent", CreatedAt: 10}
	link := Proposal{ID: "link", NotebookID: "shared", Kind: "link", Name: "agent", CreatedAt: 11, Link: &FolderLink{}}
	invalid := Proposal{ID: "invalid", NotebookID: "shared", Kind: "patch", Name: "agent", CreatedAt: 12}
	data, err := json.Marshal([]Proposal{valid, link, invalid})
	require.NoError(t, err)
	storage := &memoryProposalStore{data: data}
	service := New(&testLibrary{}, &testSettings{}, "")
	service.SetProposalStore(storage)
	require.Equal(t, []string{"valid"}, []string{service.pending["valid"].ID})
	stored := []Proposal{}
	require.NoError(t, json.Unmarshal(storage.data, &stored))
	require.Len(t, stored, 1)
	require.Equal(t, "valid", stored[0].ID)
}

func TestDisabledAccessClearsPendingProposals(t *testing.T) {
	fixture := newAgentFixture(t, domain.Note{ID: "note", Title: "Note", Body: "before", Status: domain.NoteStatusActive, UpdatedAt: 1})
	storage := &memoryProposalStore{}
	fixture.svc.SetProposalStore(storage)
	fixture.configure(true, false)
	fixture.connect()
	read := fixture.call("read_note", map[string]any{"noteId": "note"})
	fixture.call("propose_patch_note", map[string]any{
		"noteId":  "note",
		"version": read["version"],
		"edits":   []any{map[string]any{"oldText": "before", "newText": "after"}},
	})
	_, err := fixture.svc.Configure(false, nil, false, nil)
	require.NoError(t, err)
	require.Empty(t, storage.data)
	require.Empty(t, fixture.svc.Get().Pending)
}

func TestRestoreCapsPendingProposals(t *testing.T) {
	proposals := make([]Proposal, maxPending+2)
	for index := range proposals {
		proposals[index] = Proposal{ID: string(rune('a' + index)), NotebookID: "shared", Kind: "create", Name: "agent", CreatedAt: int64(index + 1)}
	}
	data, err := json.Marshal(proposals)
	require.NoError(t, err)
	service := New(&testLibrary{}, &testSettings{}, "")
	service.SetProposalStore(&memoryProposalStore{data: data})
	require.Len(t, service.pending, maxPending)
	require.NotContains(t, service.pending, "a")
}

func TestRestoreIgnoresCorruptProposalFile(t *testing.T) {
	storage := &memoryProposalStore{data: []byte("not json")}
	service := New(&testLibrary{}, &testSettings{}, "")
	service.SetProposalStore(storage)
	require.Empty(t, service.pending)
	require.True(t, storage.cleared)
	require.NoError(t, service.WithPendingBodies(func([]string) error { return nil }))
}
