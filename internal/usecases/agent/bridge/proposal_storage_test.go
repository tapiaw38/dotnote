package bridge

import (
	"encoding/json"
	"testing"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

type memoryProposalStore struct {
	data    []byte
	cleared bool
}

func (s *memoryProposalStore) Load() ([]byte, error) { return s.data, nil }
func (s *memoryProposalStore) Save(data []byte) error {
	s.data = append([]byte(nil), data...)
	s.cleared = false
	return nil
}
func (s *memoryProposalStore) Clear() error {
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
}
