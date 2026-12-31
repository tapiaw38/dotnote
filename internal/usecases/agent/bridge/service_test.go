package bridge

import (
	"errors"
	"strings"
	"testing"
	"time"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/assert"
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
	p, err := svc.Review(pid)
	require.NoError(t, err)
	require.Equal(t, "world", p.After)
	require.NoError(t, svc.Reject(pid))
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
	var found bool
	for _, template := range templates {
		if template.ID == "note:template:agent-session" {
			found = true
			require.Contains(t, template.AgentInstructions, "repository and branch")
			require.NotContains(t, template.Body, template.AgentInstructions)
		}
	}
	require.True(t, found)
}

type agentFixture struct {
	t        *testing.T
	lib      *testLibrary
	settings *testSettings
	svc      *Service
	session  string
}

func newAgentFixture(t *testing.T, notes ...domain.Note) *agentFixture {
	t.Helper()
	book := "shared"
	for i := range notes {
		notes[i].NotebookID = &book
	}
	f := &agentFixture{t: t, settings: &testSettings{}, lib: &testLibrary{data: domain.Library{
		Notebooks: []domain.Notebook{{ID: book, Name: "Shared"}, {ID: "second", Name: "Second"}},
		Notes:     notes,
	}}}
	f.svc = New(f.lib, f.settings, "")
	f.configure(true, false)
	return f
}

func (f *agentFixture) configure(proposals, direct bool) {
	f.t.Helper()
	restore := true
	_, err := f.svc.Configure(true, []string{"shared", "second"}, proposals, &restore, direct)
	require.NoError(f.t, err)
}

func (f *agentFixture) connect() map[string]any {
	f.t.Helper()
	f.session = f.svc.NewSession()
	return f.call("hello", map[string]any{"name": "agent"})
}

func (f *agentFixture) call(tool string, input map[string]any) map[string]any {
	f.t.Helper()
	out, err := f.svc.Dispatch(f.session, tool, input)
	require.NoError(f.t, err)
	return out.(map[string]any)
}

func TestDirectWriteNeedsProposalsAllowed(t *testing.T) {
	create := map[string]any{"notebookId": "shared", "title": "New", "body": "x"}
	tests := map[string]struct {
		proposals, direct, allowed bool
	}{
		"when only direct write is on": {direct: true},
		"when only proposals are on":   {proposals: true},
		"when both are on":             {proposals: true, direct: true, allowed: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			f := newAgentFixture(t)
			f.configure(tc.proposals, tc.direct)

			assert.Equal(t, tc.allowed, f.connect()["directWrite"])
			_, err := f.svc.Dispatch(f.session, "create_note", create)

			if tc.allowed {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, "Direct write is disabled")
			}
			assert.Equal(t, tc.direct, f.svc.Get().DirectWrite, "the preference is kept")
			assert.Equal(t, tc.direct, f.settings.value.DirectWrite, "the preference is saved")
		})
	}
}

func TestSavedDirectWriteIsShownBeforeEnablingAgain(t *testing.T) {
	f := newAgentFixture(t)
	f.settings.value = Settings{DirectWrite: true}

	state := New(f.lib, f.settings, "").Get()

	assert.True(t, state.DirectWrite, "otherwise the next save from Preferences would lose it")
	assert.False(t, state.Enabled)
}

func TestSuspendingKeepsTheSavedAccess(t *testing.T) {
	f := newAgentFixture(t)
	f.configure(true, true)
	f.connect()
	f.call("propose_create_note", map[string]any{"notebookId": "shared", "title": "New", "body": "x"})
	saved := f.settings.value

	f.svc.Suspend()

	state := f.svc.Get()
	assert.Equal(t, saved, f.settings.value)
	assert.False(t, state.Enabled)
	assert.Len(t, state.Pending, 1, "a socket failure does not discard work waiting for review")
	assert.ElementsMatch(t, []string{"shared", "second"}, state.Books, "Preferences offer the saved access again")
	assert.True(t, state.Writes && state.DirectWrite)
	_, err := f.svc.Dispatch(f.session, "list_notebooks", nil)
	require.ErrorContains(t, err, "Enable agent access")

	next := New(f.lib, f.settings, "")
	restored, err := next.RestoreSaved()
	require.NoError(t, err)
	assert.True(t, restored.Enabled && restored.Writes && restored.DirectWrite)
}

func TestStateKeepsItsOrder(t *testing.T) {
	f := newAgentFixture(t)
	now := time.Unix(1_700_000_000, 0)
	f.svc.WithClock(func() time.Time { return now })
	titles, projects := []string{}, []string{}
	for i := range 12 {
		name := string(rune('a' + i))
		titles, projects = append(titles, name), append(projects, name)
		now = now.Add(time.Second)
		f.session = f.svc.NewSession()
		f.call("hello", map[string]any{"name": "agent", "project": name})
		f.call("propose_create_note", map[string]any{"notebookId": "shared", "title": name, "body": "x"})
	}

	state := f.svc.Get()

	gotTitles, gotProjects := []string{}, []string{}
	for i := range state.Pending {
		gotTitles, gotProjects = append(gotTitles, state.Pending[i].Title), append(gotProjects, state.Clients[i].Project)
	}
	assert.Equal(t, titles, gotTitles, "oldest proposal first")
	assert.Equal(t, projects, gotProjects, "oldest connection first")
	assert.Equal(t, []string{"second", "shared"}, state.Books)
}

func TestReadNoteDescribesItsTemplateLikeListTemplates(t *testing.T) {
	source := builtinTemplates()[0].ID
	f := newAgentFixture(t, domain.Note{ID: "n", Title: "N", Body: "x", Status: "Active", SourceTemplateID: &source})
	f.connect()

	listed := f.call("list_templates", nil)["templates"].([]TemplateOutputData)
	read := f.call("read_note", map[string]any{"noteId": "n"})["sourceTemplate"]

	assert.JSONEq(t, string(mustJSON(t, listed[0])), string(mustJSON(t, read)))
}

func TestDirectMoveReleasesAConflictedCopy(t *testing.T) {
	tests := map[string]struct {
		target string
		copy   bool
	}{
		"when it goes to another notebook": {target: "second"},
		"when it stays in its notebook":    {target: "shared", copy: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			f := newAgentFixture(t, domain.Note{ID: "n", Title: "N", Body: "x", Status: "Active", ConflictCopy: true})
			f.configure(true, true)
			f.connect()
			version := f.call("read_note", map[string]any{"noteId": "n"})["version"]

			f.call("move_note", map[string]any{"noteId": "n", "version": version, "notebookId": tc.target})

			assert.Equal(t, tc.target, *f.lib.data.Notes[0].NotebookID)
			assert.Equal(t, tc.copy, f.lib.data.Notes[0].ConflictCopy)
		})
	}
}

func TestRememberTextKeepsOneRevisionPerText(t *testing.T) {
	note := domain.Note{Title: "N", Body: "0"}
	for i := range domain.RevisionLimit + 5 {
		note.Body = strings.Repeat("x", i)
		rememberText(&note, int64(i))
		rememberText(&note, int64(i))
	}

	require.Len(t, note.Revisions, domain.RevisionLimit)
	assert.Equal(t, note.Body, note.Revisions[0].Body)
	assert.Len(t, note.Revisions[1].Body, len(note.Body)-1)
}
