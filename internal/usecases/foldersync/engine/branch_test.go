package engine_test

import (
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/usecases/foldersync/engine"
)

func TestPollingUpdatesLinkedNotebookBranchOnlyWhenChanged(t *testing.T) {
	s, _, folder, root := setup(t)
	gitDir := filepath.Join(folder, ".git")
	if err := os.MkdirAll(filepath.Join(gitDir, "refs", "heads", "feature"), 0700); err != nil {
		t.Fatal(err)
	}
	writeGitFile(t, filepath.Join(gitDir, "HEAD"), "ref: refs/heads/feature/one\n")
	writeGitFile(t, filepath.Join(gitDir, "refs", "heads", "feature", "one"), "0123456789abcdef0123456789abcdef01234567\n")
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
	writeGitFile(t, filepath.Join(gitDir, "HEAD"), "ref: refs/heads/feature/two\n")
	writeGitFile(t, filepath.Join(gitDir, "refs", "heads", "feature", "two"), "abcdef0123456789abcdef0123456789abcdef01\n")
	if err := s.SyncNow(); err != nil {
		t.Fatal(err)
	}
	if got := s.Status()[0].Branch; got != "feature/two" || events != 2 {
		t.Fatalf("branch=%q events=%d", got, events)
	}
}

func TestPollingShowsShortCommitAndClearsUnavailableBranch(t *testing.T) {
	s, _, folder, root := setup(t)
	gitDir := filepath.Join(folder, ".git")
	if err := os.MkdirAll(gitDir, 0700); err != nil {
		t.Fatal(err)
	}
	writeGitFile(t, filepath.Join(gitDir, "HEAD"), "abcdef0123456789abcdef0123456789abcdef01\n")
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.SyncNow(); err != nil {
		t.Fatal(err)
	}
	if got := s.Status()[0].Branch; got != "abcdef0" {
		t.Fatalf("short commit=%q", got)
	}
	writeGitFile(t, filepath.Join(gitDir, "HEAD"), "ref: refs/heads/.invalid\n")
	if err := s.SyncNow(); err != nil {
		t.Fatal(err)
	}
	if got := s.Status()[0].Branch; got != "" {
		t.Fatalf("unavailable branch=%q", got)
	}
}

func TestPausedLinkDoesNotExposeBranch(t *testing.T) {
	s, _, folder, root := setup(t)
	gitDir := filepath.Join(folder, ".git")
	if err := os.MkdirAll(gitDir, 0700); err != nil {
		t.Fatal(err)
	}
	writeGitFile(t, filepath.Join(gitDir, "HEAD"), "ref: refs/heads/private\n")
	writeGitFile(t, filepath.Join(gitDir, "refs", "heads", "private"), "0123456789abcdef0123456789abcdef01234567\n")
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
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

func writeGitFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}
