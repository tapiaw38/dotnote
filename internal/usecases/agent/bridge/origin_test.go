package bridge

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"dotnote/internal/adapters/datasources/agentproposals"
	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestRequestOriginValidatesClientContext(t *testing.T) {
	client := &session{Client: Client{Name: "Codex", Project: "fallback"}}
	tests := map[string]struct {
		input map[string]any
		valid bool
	}{
		"valid context":          {map[string]any{"origin": map[string]any{"project": "api", "branch": "feat/a_%", "commit": "abcdef0123456789"}}, true},
		"old client":             {map[string]any{}, true},
		"invalid path discarded": {map[string]any{"origin": map[string]any{"project": "/private/project", "branch": "", "commit": ""}}, true},
		"control discarded":      {map[string]any{"origin": map[string]any{"project": "bad\nname", "branch": "", "commit": ""}}, true},
		"too long discarded":     {map[string]any{"origin": map[string]any{"project": string(make([]byte, 129)), "branch": "", "commit": ""}}, true},
		"bad commit discarded":   {map[string]any{"origin": map[string]any{"project": "api", "branch": "main", "commit": "not-hexadecimal"}}, true},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			origin, err := requestOrigin(client, test.input, 42)
			if test.valid {
				require.NoError(t, err)
				require.Equal(t, int64(42), origin.At)
				require.Equal(t, "Codex", origin.Client)
				if name == "old client" {
					require.Equal(t, "fallback", origin.Project)
				}
			} else {
				require.Error(t, err)
				require.Nil(t, origin)
			}
		})
	}
}

func TestRequestOriginDiscardsInvalidContextWithoutRejectingWrite(t *testing.T) {
	client := &session{Client: Client{Name: "Codex", Project: "/"}}
	origin, err := requestOrigin(client, map[string]any{"origin": map[string]any{"project": string(make([]byte, 129)), "branch": "main", "commit": "invalid"}}, 42)
	require.NoError(t, err)
	require.Equal(t, &domain.NoteOrigin{Client: "Codex", Branch: "main", At: 42}, origin)
}

func TestProposalOriginUsesWireFields(t *testing.T) {
	encoded, err := json.Marshal(struct {
		Origin *ProposalOrigin `json:"origin,omitempty"`
	}{Origin: proposalOrigin(&domain.NoteOrigin{Client: "Claude Code", Project: "api", At: 42})})
	require.NoError(t, err)
	require.JSONEq(t, `{"origin":{"client":"Claude Code","project":"api","branch":"","commit":"","at":42}}`, string(encoded))
}

func TestAcceptedProposalUsesOriginFromProposalTime(t *testing.T) {
	fixture := newAgentFixture(t, domain.Note{ID: "note", Title: "Note", Body: "before", Status: domain.NoteStatusActive, UpdatedAt: 1})
	store := agentproposals.New(t.TempDir())
	fixture.svc.SetProposalStore(store)
	fixture.configure(true, false)
	fixture.svc.WithClock(func() time.Time { return time.UnixMilli(10) })
	fixture.connect()
	read := fixture.call("read_note", map[string]any{"noteId": "note"})
	context := map[string]any{"project": "proposal-project", "branch": "feature/proposal", "commit": "abcdef0123456789"}
	proposal := fixture.call("propose_patch_note", map[string]any{
		"noteId": "note", "version": read["version"], "origin": context,
		"edits": []any{map[string]any{"oldText": "before", "newText": "after"}},
	})
	proposalID := proposal["proposalId"].(string)
	restarted := New(fixture.lib, fixture.settings, "")
	restarted.SetProposalStore(store)
	_, err := restarted.Configure(true, []string{"shared", "second"}, true, nil)
	require.NoError(t, err)
	restarted.WithClock(func() time.Time { return time.UnixMilli(90) })
	_, err = restarted.Accept(proposalID)
	require.NoError(t, err)
	require.Equal(t, &domain.NoteOrigin{Client: "agent", Project: "proposal-project", Branch: "feature/proposal", Commit: "abcdef0123456789", At: 10}, fixture.lib.data.Notes[0].Origin)
}

func TestDirectCreateNoteRecordsOrigin(t *testing.T) {
	fixture := newAgentFixture(t)
	fixture.configure(true, true)
	fixture.svc.WithClock(func() time.Time { return time.UnixMilli(25) })
	fixture.connect()
	fixture.call("create_note", map[string]any{
		"notebookId": "shared", "title": "New", "body": "Body",
		"origin": map[string]any{"project": "new-project", "branch": "main", "commit": "abcdef0123456789"},
	})
	require.Equal(t, &domain.NoteOrigin{Client: "agent", Project: "new-project", Branch: "main", Commit: "abcdef0123456789", At: 25}, fixture.lib.data.Notes[0].Origin)
}

func TestAgentResponsesDoNotExposeOriginOrPaths(t *testing.T) {
	fixture := newAgentFixture(t, domain.Note{ID: "note", Title: "Note", Body: "safe", Status: domain.NoteStatusActive, UpdatedAt: 1, Origin: &domain.NoteOrigin{Client: "origin-agent-marker", Project: "origin-project-marker", Branch: "origin-branch-marker", Commit: "abcdef0123456789", At: 2}})
	fixture.configure(true, false)
	fixture.connect()
	read := fixture.call("read_note", map[string]any{"noteId": "note"})
	encoded, err := json.Marshal(read)
	require.NoError(t, err)
	for _, marker := range []string{"origin-agent-marker", "origin-project-marker", "origin-branch-marker", "abcdef0123456789"} {
		require.NotContains(t, string(encoded), marker)
	}
	results := fixture.call("search_notes", map[string]any{"query": "repo:origin-project-marker"})
	require.Len(t, results["notes"], 1)
	encoded, err = json.Marshal(results)
	require.NoError(t, err)
	for _, marker := range []string{"origin-agent-marker", "origin-project-marker", "origin-branch-marker", "abcdef0123456789"} {
		require.NotContains(t, string(encoded), marker)
	}
}

func TestSearchNotesAppliesLimitAfterOriginFiltering(t *testing.T) {
	book := "shared"
	notes := make([]domain.Note, 0, 33)
	for index := 0; index < 30; index++ {
		notes = append(notes, domain.Note{ID: fmt.Sprintf("plain-%02d", index), NotebookID: &book, Title: "Plain", Body: "safe", Status: domain.NoteStatusActive, UpdatedAt: float64(100 + index)})
	}
	for index := 0; index < 3; index++ {
		notes = append(notes, domain.Note{ID: fmt.Sprintf("branch-%02d", index), NotebookID: &book, Title: "Branch", Body: "safe", Status: domain.NoteStatusActive, UpdatedAt: float64(3 - index), Origin: &domain.NoteOrigin{Branch: "main"}})
	}
	fixture := newAgentFixture(t, notes...)
	fixture.configure(true, false)
	fixture.connect()
	results := fixture.call("search_notes", map[string]any{"query": "branch:main", "limit": 2})
	found := results["notes"].([]map[string]any)
	require.Len(t, found, 2)
	for _, raw := range found {
		require.Contains(t, []string{"branch-00", "branch-01", "branch-02"}, raw["id"])
	}
}

func TestDirectAgentTextWriteReplacesOriginButMetadataWriteDoesNot(t *testing.T) {
	fixture := newAgentFixture(t, domain.Note{ID: "note", Title: "Note", Body: "before", Status: domain.NoteStatusActive, UpdatedAt: 1})
	fixture.configure(true, true)
	fixture.connect()
	at := time.Now()
	fixture.svc.now = func() time.Time { return at }
	read := fixture.call("read_note", map[string]any{"noteId": "note"})
	context := map[string]any{"project": "fresh-project", "branch": "feature/a", "commit": "abcdef0123456789"}
	fixture.call("update_note", map[string]any{"noteId": "note", "version": read["version"], "body": "after", "origin": context})
	require.Equal(t, &domain.NoteOrigin{Client: "agent", Project: "fresh-project", Branch: "feature/a", Commit: "abcdef0123456789", At: at.UnixMilli()}, fixture.lib.data.Notes[0].Origin)
	updated := fixture.lib.data.Notes[0].Origin
	read = fixture.call("read_note", map[string]any{"noteId": "note"})
	fixture.call("set_note_status", map[string]any{"noteId": "note", "version": read["version"], "status": "Completed", "origin": map[string]any{"project": "ignored", "branch": "", "commit": ""}})
	require.Equal(t, updated, fixture.lib.data.Notes[0].Origin)
}
