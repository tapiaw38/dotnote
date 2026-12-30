package bridge

import (
	"encoding/json"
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
	fixture := newAgentFixture(t, domain.Note{ID: "note", Title: "Note", Body: "safe", Status: domain.NoteStatusActive, UpdatedAt: 1, Origin: &domain.NoteOrigin{Client: "Codex", Project: "project", Branch: "secret-branch", Commit: "abcdef0", At: 2}})
	fixture.configure(true, false)
	fixture.connect()
	read := fixture.call("read_note", map[string]any{"noteId": "note"})
	encoded, err := json.Marshal(read)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), "/private/project")
	require.NotContains(t, string(encoded), "secret-branch")
	require.NotContains(t, string(encoded), "abcdef0")
	results := fixture.call("search_notes", map[string]any{"query": "repo:project"})
	require.Len(t, results["notes"], 1)
	encoded, err = json.Marshal(results)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), "/private/project")
}

func TestDirectAgentTextWriteReplacesOriginButMetadataWriteDoesNot(t *testing.T) {
	fixture := newAgentFixture(t, domain.Note{ID: "note", Title: "Note", Body: "before", Status: domain.NoteStatusActive, UpdatedAt: 1})
	fixture.configure(true, true)
	fixture.connect()
	read := fixture.call("read_note", map[string]any{"noteId": "note"})
	context := map[string]any{"project": "fresh-project", "branch": "feature/a", "commit": "abcdef0123456789"}
	fixture.call("update_note", map[string]any{"noteId": "note", "version": read["version"], "body": "after", "origin": context})
	require.Equal(t, &domain.NoteOrigin{Client: "agent", Project: "fresh-project", Branch: "feature/a", Commit: "abcdef0123456789", At: fixture.svc.now().UnixMilli()}, fixture.lib.data.Notes[0].Origin)
	updated := fixture.lib.data.Notes[0].Origin
	read = fixture.call("read_note", map[string]any{"noteId": "note"})
	fixture.call("set_note_status", map[string]any{"noteId": "note", "version": read["version"], "status": "Completed", "origin": map[string]any{"project": "ignored", "branch": "", "commit": ""}})
	require.Equal(t, updated, fixture.lib.data.Notes[0].Origin)
}
