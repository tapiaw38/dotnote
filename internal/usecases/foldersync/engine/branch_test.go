package engine_test

import (
	"os"
	"testing"

	"dotnote/internal/platform/fsutil/fsutiltest"
	"dotnote/internal/usecases/foldersync/engine"
)

type fakeBranchReader map[string]string

func (r fakeBranchReader) ReadBranch(folder string) string {
	return r[folder]
}

func TestPollingUpdatesLinkedNotebookBranchOnlyWhenChanged(t *testing.T) {
	reader := fakeBranchReader{}
	s, _, folder, root := setup(t, reader)
	resolved := fsutiltest.Canonical(t, folder)
	reader[resolved] = "feature/one"
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	events := 0
	s.SetStateListener(func() { events++ })
	if err := s.SyncNow(); err != nil {
		t.Fatal(err)
	}
	if got := s.Status()[0].Branch; got != "feature/one" || events != 1 {
		t.Fatalf("branch=%q events=%d", got, events)
	}
	if err := s.SyncNow(); err != nil {
		t.Fatal(err)
	}
	if events != 1 {
		t.Fatalf("unchanged branch emitted event: %d", events)
	}
	reader[resolved] = "feature/two"
	if err := s.SyncNow(); err != nil {
		t.Fatal(err)
	}
	if got := s.Status()[0].Branch; got != "feature/two" || events != 2 {
		t.Fatalf("branch=%q events=%d", got, events)
	}
}

func TestPollingShowsShortCommitAndClearsUnavailableBranch(t *testing.T) {
	reader := fakeBranchReader{}
	s, _, folder, root := setup(t, reader)
	resolved := fsutiltest.Canonical(t, folder)
	reader[resolved] = "abcdef0"
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.SyncNow(); err != nil {
		t.Fatal(err)
	}
	if got := s.Status()[0].Branch; got != "abcdef0" {
		t.Fatalf("short commit=%q", got)
	}
	reader[resolved] = ""
	if err := s.SyncNow(); err != nil {
		t.Fatal(err)
	}
	if got := s.Status()[0].Branch; got != "" {
		t.Fatalf("unavailable branch=%q", got)
	}
}

func TestPausedLinkDoesNotExposeBranch(t *testing.T) {
	reader := fakeBranchReader{}
	s, _, folder, root := setup(t, reader)
	resolved := fsutiltest.Canonical(t, folder)
	reader[resolved] = "private"
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	delete(reader, resolved)
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		_ = s.SyncNow()
	}
	if binding := s.Status()[0]; binding.State != engine.StatePaused || binding.Branch != "" {
		t.Fatalf("paused binding exposed state: %+v", binding)
	}
}
