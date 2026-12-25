package bridge

import (
	"errors"
	"testing"
	"time"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

type testLibrary struct{ data domain.Library }

func (l *testLibrary) Load() (*domain.Library, error)              { c := l.data; return &c, nil }
func (l *testLibrary) Update(fn func(*domain.Library) error) error { return fn(&l.data) }

type testSettings struct{ value Settings }

func (s *testSettings) Load() (Settings, error) { return s.value, nil }
func (s *testSettings) Save(v Settings) error   { s.value = v; return nil }

func TestBridgeScopeProposalAndExpiry(t *testing.T) {
	parent, child := "parent", "child"
	lib := &testLibrary{data: domain.Library{Notebooks: []domain.Notebook{{ID: parent, Name: "Parent"}, {ID: child, Name: "Child", ParentID: &parent}}, Notes: []domain.Note{{ID: "n", Title: "N", Body: "hello", NotebookID: &child, Status: "Active", UpdatedAt: 1}}}}
	settings := &testSettings{}
	now := time.Unix(1000, 0)
	svc := New(lib, settings, "/tmp/profile/agent-bridge/mcp.sock")
	svc.WithClock(func() time.Time { return now })
	_, err := svc.Configure(true, []string{child}, true, nil)
	require.NoError(t, err)
	id := svc.NewSession()
	_, err = svc.Dispatch(id, "hello", map[string]any{"name": "test", "project": "demo"})
	require.NoError(t, err)
	read, err := svc.Dispatch(id, "read_note", map[string]any{"noteId": "n"})
	require.NoError(t, err)
	version := read.(map[string]any)["version"].(string)
	proposal, err := svc.Dispatch(id, "propose_patch_note", map[string]any{"noteId": "n", "version": version, "edits": []any{map[string]any{"oldText": "hello", "newText": "world"}}})
	require.NoError(t, err)
	require.Equal(t, "hello", lib.data.Notes[0].Body)
	pid := proposal.(map[string]any)["proposalId"].(string)
	p, err := svc.Claim(pid)
	require.NoError(t, err)
	require.Equal(t, "world", p.After)
	require.NoError(t, svc.Finish(pid, "rejected", ""))
	now = now.Add(10*time.Minute + time.Nanosecond)
	_, err = svc.Dispatch(id, "propose_patch_note", map[string]any{"noteId": "n", "version": version, "edits": []any{map[string]any{"oldText": "hello", "newText": "world"}}})
	require.ErrorContains(t, err, "stale")
	_, err = svc.Configure(false, nil, false, nil)
	require.NoError(t, err)
	_, err = svc.Dispatch(id, "list_notebooks", map[string]any{})
	require.ErrorContains(t, err, "Enable agent access")
	require.Nil(t, errors.Unwrap(err))
}

func TestRestoreRequiresOptInAndDropsRuntimeState(t *testing.T) {
	settings := &testSettings{value: Settings{Enabled: true, Books: []string{"b"}, Writes: true}}
	lib := &testLibrary{data: domain.Library{Notebooks: []domain.Notebook{{ID: "b", Name: "B"}}}}
	svc := New(lib, settings, "sock")
	state, err := svc.RestoreSaved()
	require.NoError(t, err)
	require.False(t, state.Enabled)
	settings.value.RestoreOnLaunch = true
	settings.value.Enabled = true
	svc = New(lib, settings, "sock")
	state, err = svc.RestoreSaved()
	require.NoError(t, err)
	require.True(t, state.Enabled)
	require.Empty(t, state.Clients)
	require.Empty(t, state.Pending)
}

func TestDirectWriteOptInVersionScopeAndUnread(t *testing.T) {
	shared, other := "shared", "other"
	lib := &testLibrary{data: domain.Library{
		Notebooks: []domain.Notebook{{ID: shared, Name: "Shared"}, {ID: other, Name: "Other"}},
		Notes:     []domain.Note{{ID: "n", Title: "N", Body: "hello", NotebookID: &shared, Status: "Active", UpdatedAt: 1}},
	}}
	settings := &testSettings{}
	now := time.UnixMilli(1000)
	svc := New(lib, settings, "/tmp/p.sock")
	svc.WithClock(func() time.Time { return now })
	if _, err := svc.Configure(true, []string{shared}, true, nil, false); err != nil {
		t.Fatal(err)
	}
	sid := svc.NewSession()
	if _, err := svc.Dispatch(sid, "hello", map[string]any{"name": "agent", "project": "p"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Dispatch(sid, "update_note", map[string]any{"noteId": "n", "version": "x", "body": "no"}); err == nil {
		t.Fatal("direct write allowed while off")
	}
	if _, err := svc.Configure(true, []string{shared}, true, nil, true); err != nil {
		t.Fatal(err)
	}
	announced := 0
	svc.SetLibraryListener(func() { announced++; _ = svc.Get() })
	read, err := svc.Dispatch(sid, "read_note", map[string]any{"noteId": "n"})
	if err != nil {
		t.Fatal(err)
	}
	version := read.(map[string]any)["version"].(string)
	updated, err := svc.Dispatch(sid, "update_note", map[string]any{"noteId": "n", "version": version, "body": "world"})
	if err != nil {
		t.Fatal(err)
	}
	require.Equal(t, "n", updated.(map[string]any)["id"])
	n := lib.data.Notes[0]
	require.Equal(t, "world", n.Body)
	require.NotNil(t, n.AgentUnread)
	require.True(t, *n.AgentUnread)
	require.NotEmpty(t, n.Revisions)
	require.Equal(t, "hello", n.Revisions[0].Body)
	require.Contains(t, svc.Get().Activity[0].Type, "write")
	if _, err := svc.Dispatch(sid, "update_note", map[string]any{"noteId": "n", "version": version, "body": "stale"}); err == nil {
		t.Fatal("stale direct write allowed")
	}
	if _, err := svc.Dispatch(sid, "move_note", map[string]any{"noteId": "n", "version": version, "notebookId": other}); err == nil {
		t.Fatal("move outside shared scope allowed")
	}
	require.Equal(t, 1, announced, "only a successful write is announced")
}

func TestListTemplatesIncludesAgentInstructions(t *testing.T) {
	s := &Service{scope: map[string]bool{"b": true}, sessions: map[string]*session{}, pending: map[string]*Proposal{}, now: func() time.Time { return time.Unix(1, 0) }}
	sid := s.NewSession()
	_, err := s.Dispatch(sid, "hello", map[string]any{"name": "a", "project": "p"})
	require.NoError(t, err)
	res, err := s.Dispatch(sid, "list_templates", map[string]any{})
	require.NoError(t, err)
	templates := res.(map[string]any)["templates"].([]TemplateOutputData)
	require.NotEmpty(t, templates)
}
