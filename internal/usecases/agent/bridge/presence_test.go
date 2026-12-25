package bridge

import (
	"testing"
	"time"

	"dotnote/internal/domain"
	"dotnote/internal/usecases/foldersync/engine"
)

type fakeSounds struct{ connected, proposed, previewed int }

func (f *fakeSounds) Connected() { f.connected++ }
func (f *fakeSounds) Proposed()  { f.proposed++ }
func (f *fakeSounds) Preview(bool) {
	f.previewed++
}

type soundFixture struct {
	t      *testing.T
	svc    *Service
	now    time.Time
	sounds *fakeSounds
}

func newSoundFixture(t *testing.T) *soundFixture {
	t.Helper()
	book := "book"
	lib := &syncLibrary{lib: &domain.Library{Notebooks: []domain.Notebook{{ID: book, Name: "Shared"}}}}
	f := &soundFixture{t: t, svc: New(lib, &syncSettings{}, ""), now: time.Unix(1_700_000_000, 0), sounds: &fakeSounds{}}
	f.svc.WithClock(func() time.Time { return f.now })
	f.svc.SetSounds(f.sounds)
	f.enable()
	return f
}

func (f *soundFixture) enable() {
	f.t.Helper()
	if _, err := f.svc.Configure(true, []string{"book"}, true, nil); err != nil {
		f.t.Fatal(err)
	}
}

func (f *soundFixture) connect(name, project string) string {
	f.t.Helper()
	id := f.svc.NewSession()
	if _, err := f.svc.Dispatch(id, "hello", map[string]any{"name": name, "project": project}); err != nil {
		f.t.Fatal(err)
	}
	return id
}

func (f *soundFixture) expect(want int, step string) {
	f.t.Helper()
	if got := f.sounds.connected; got != want {
		f.t.Fatalf("%s: %d connection sounds, want %d", step, got, want)
	}
	f.sounds.connected = 0
}

func (f *soundFixture) expectProposals(want int, step string) {
	f.t.Helper()
	if got := f.sounds.proposed; got != want {
		f.t.Fatalf("%s: %d proposal sounds, want %d", step, got, want)
	}
	f.sounds.proposed = 0
}

func (f *soundFixture) wait(d time.Duration) { f.now = f.now.Add(d) }

func TestConnectionSoundIsNotRepeatedByReconnects(t *testing.T) {
	f := newSoundFixture(t)
	f.expect(0, "starting the bridge")
	first := f.connect("codex", "app")
	f.expect(1, "first connection")
	if _, err := f.svc.Dispatch(first, "list_notebooks", nil); err != nil {
		t.Fatal(err)
	}
	f.svc.DropSession(first)
	f.expect(0, "reading and disconnecting")
	for range 30 {
		f.wait(time.Minute)
		f.svc.DropSession(f.connect("codex", "app"))
	}
	f.expect(0, "reconnecting")
	f.wait(connectionQuiet)
	held := f.connect("codex", "app")
	f.expect(1, "back after being away")
	f.wait(time.Hour)
	f.connect("codex", "app")
	f.expect(0, "second session of a connected client")
	f.svc.DropSession(held)
}

func TestConnectionSoundSoundsOnceForSeveralAtOnce(t *testing.T) {
	f := newSoundFixture(t)
	for _, project := range []string{"a", "b", "c"} {
		f.connect("codex", project)
	}
	f.connect("claude", "a")
	f.expect(1, "several together")
	f.wait(connectionGap)
	f.connect("codex", "d")
	f.expect(1, "a different project later")
}

func TestConnectionSoundSurvivesDisablingTheBridge(t *testing.T) {
	f := newSoundFixture(t)
	f.connect("codex", "app")
	f.expect(1, "first")
	if _, err := f.svc.Configure(false, nil, false, nil); err != nil {
		t.Fatal(err)
	}
	f.enable()
	f.wait(connectionQuiet)
	f.connect("codex", "app")
	f.expect(1, "sessions dropped by disabling must not mute the client")
}

func TestConnectionSoundPreference(t *testing.T) {
	f := newSoundFixture(t)
	if !f.svc.Get().ConnectionSound {
		t.Fatal("off by default")
	}
	state, err := f.svc.MuteConnectionSound(true)
	if err != nil || state.ConnectionSound {
		t.Fatal("not muted", err)
	}
	f.connect("codex", "app")
	f.expect(0, "muted")
	f.svc.PreviewSound(false)
	f.svc.PreviewSound(true)
	if f.sounds.previewed != 2 {
		t.Fatal("previews must work while muted")
	}
	f.enable()
	if f.svc.Get().ConnectionSound {
		t.Fatal("configuring the bridge turned it on again")
	}
	if _, err := f.svc.MuteConnectionSound(false); err != nil {
		t.Fatal(err)
	}
	f.wait(time.Hour)
	f.connect("claude", "app")
	f.expect(1, "on again")
}

type fakeLinker struct{ fail bool }

func (l *fakeLinker) CheckLink(req engine.LinkRequest) (engine.LinkPreview, error) {
	return engine.LinkPreview{Folder: req.Folder}, nil
}
func (l *fakeLinker) Link(engine.LinkRequest, engine.LinkCommit) (engine.LinkResult, error) {
	if l.fail {
		return engine.LinkResult{}, errTestRevoked
	}
	return engine.LinkResult{}, nil
}
func (l *fakeLinker) LinkedNotebooks() []string { return nil }
func (l *fakeLinker) Binding(string) (engine.Binding, bool) {
	return engine.Binding{}, false
}
func (l *fakeLinker) Available(string) bool { return true }
func (l *fakeLinker) CheckRelink(req engine.RelinkRequest) (engine.RelinkPreview, error) {
	return engine.RelinkPreview{Folder: req.Folder}, nil
}
func (l *fakeLinker) Relink(engine.RelinkRequest, engine.LinkCommit) (engine.LinkResult, error) {
	return engine.LinkResult{}, nil
}

func (f *soundFixture) call(session, tool string, input map[string]any) map[string]any {
	f.t.Helper()
	out, err := f.svc.Dispatch(session, tool, input)
	if err != nil {
		f.t.Fatalf("%s: %v", tool, err)
	}
	result, _ := out.(map[string]any)
	return result
}

func TestProposalSound(t *testing.T) {
	f := newSoundFixture(t)
	noteID := "a0000000-0000-4000-8000-000000000001"
	book := "book"
	f.svc.library.(*syncLibrary).lib.Notes = []domain.Note{{ID: noteID, NotebookID: &book, Title: "N", Body: "- [ ] task", Status: "Active", UpdatedAt: 1}}
	linker := &fakeLinker{}
	f.svc.SetFolderLinker(linker)
	session := f.connect("codex", "app")
	f.svc.DropSession(session)
	f.expect(1, "first connection")
	session = f.connect("codex", "app")
	f.expect(0, "reconnection")
	version := f.call(session, "read_note", map[string]any{"noteId": noteID})["version"]
	proposals := map[string]map[string]any{
		"propose_create_note":      {"notebookId": book, "title": "New", "body": "x"},
		"propose_patch_note":       {"noteId": noteID, "version": version, "edits": []any{map[string]any{"oldText": "task", "newText": "job"}}},
		"propose_set_note_status":  {"noteId": noteID, "version": version, "status": "Completed"},
		"propose_set_task_checked": {"noteId": noteID, "version": version, "line": float64(1), "checked": true},
		"propose_link_folder":      {"notebookId": book, "folder": "/tmp/specs"},
	}
	ids := map[string]string{}
	for tool, input := range proposals {
		f.wait(proposalWindow)
		ids[tool] = f.call(session, tool, input)["proposalId"].(string)
		f.expectProposals(1, tool)
	}
	f.wait(proposalWindow)
	create := proposals["propose_create_note"]
	f.call(session, "propose_create_note", create)
	f.call(session, "propose_create_note", create)
	f.wait(proposalWindow - time.Second)
	f.call(session, "propose_create_note", create)
	f.expectProposals(1, "a burst")
	f.wait(time.Second)
	f.call(session, "propose_create_note", create)
	f.expectProposals(1, "after the window")
	f.wait(time.Hour)
	if _, err := f.svc.Claim(ids["propose_create_note"]); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Finish(ids["propose_create_note"], "accepted", noteID); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Finish(ids["propose_patch_note"], "rejected", ""); err != nil {
		t.Fatal(err)
	}
	linker.fail = true
	if _, err := f.svc.Approve(ids["propose_link_folder"]); err == nil {
		t.Fatal("approved")
	}
	if _, err := f.svc.Dispatch(session, "propose_create_note", map[string]any{"notebookId": "nope", "title": "x", "body": "x"}); err == nil {
		t.Fatal("accepted")
	}
	f.expectProposals(0, "approve, reject, fail, refused")
	if _, err := f.svc.Configure(true, []string{book}, true, nil, true); err != nil {
		t.Fatal(err)
	}
	f.call(session, "create_note", create)
	f.expectProposals(0, "direct write")
}

func TestSoundPreferencesAreIndependent(t *testing.T) {
	f := newSoundFixture(t)
	create := map[string]any{"notebookId": "book", "title": "New", "body": "x"}
	if _, err := f.svc.MuteProposalSound(true); err != nil {
		t.Fatal(err)
	}
	session := f.connect("codex", "app")
	f.call(session, "propose_create_note", create)
	f.expect(1, "connection still on")
	f.expectProposals(0, "proposal muted")
	f.enable()
	if state := f.svc.Get(); state.ProposalSound || !state.ConnectionSound {
		t.Fatalf("preferences %v %v", state.ProposalSound, state.ConnectionSound)
	}
	if _, err := f.svc.MuteProposalSound(false); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.MuteConnectionSound(true); err != nil {
		t.Fatal(err)
	}
	f.wait(time.Hour)
	session = f.connect("claude", "app")
	f.call(session, "propose_create_note", create)
	f.expect(0, "connection muted")
	f.expectProposals(1, "proposal still on")
}
