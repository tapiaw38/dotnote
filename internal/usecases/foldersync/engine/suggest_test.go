package engine_test

import (
	"os"
	"path/filepath"
	"testing"
)

func openspec(t *testing.T) (f *relinkFixture, repo, change string) {
	t.Helper()
	f = newRelink(t, map[string]string{"x.md": "x"}, nil)
	base, _ := filepath.EvalSymlinks(t.TempDir())
	repo = filepath.Join(base, "repo")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	change = filepath.Join(repo, "openspec", "changes", "mine")
	for path, body := range map[string]string{"proposal.md": "my proposal", "design.md": "my design", "tasks.md": "my tasks", "specs/a/spec.md": "my spec"} {
		write(t, filepath.Join(change, path), body)
		write(t, filepath.Join(repo, "openspec", "changes", "sibling", path), "sibling "+body)
	}
	if _, err := f.s.Disable("root"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.Enable(change, "root", nil); err != nil {
		t.Fatal(err)
	}
	return f, repo, change
}

func TestSuggestFindsAnArchivedChange(t *testing.T) {
	f, repo, change := openspec(t)
	if found, err := f.s.Suggest("root"); err != nil || len(found) != 0 {
		t.Fatalf("suggested while the folder is there: %v %v", found, err)
	}
	archived := filepath.Join(repo, "openspec", "changes", "archive", "2026-12-23-mine")
	if err := os.MkdirAll(filepath.Dir(archived), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(change, archived); err != nil {
		t.Fatal(err)
	}
	for _, decoy := range []string{filepath.Join(repo, "node_modules", "mine"), filepath.Join(repo, ".cache", "mine"), filepath.Join(filepath.Dir(repo), "outside")} {
		write(t, filepath.Join(decoy, "proposal.md"), "my proposal")
		write(t, filepath.Join(decoy, "design.md"), "my design")
		write(t, filepath.Join(decoy, "tasks.md"), "my tasks")
	}
	found, err := f.s.Suggest("root")
	if err != nil || len(found) != 1 || found[0].Folder != archived || !found[0].Preferred || found[0].Identical != 5 || found[0].Total != 5 {
		t.Fatalf("%+v %v", found, err)
	}
	twin := filepath.Join(repo, "copy")
	for path, body := range map[string]string{"proposal.md": "my proposal", "design.md": "my design", "tasks.md": "my tasks", "specs/a/spec.md": "my spec", "x.md": "x"} {
		write(t, filepath.Join(twin, path), body)
	}
	found, err = f.s.Suggest("root")
	if err != nil || len(found) != 2 || found[0].Preferred || found[1].Preferred {
		t.Fatalf("tie: %+v %v", found, err)
	}
}

func TestSuggestNeverSearchesTheHomeFolder(t *testing.T) {
	f := newRelink(t, seed, nil)
	found, err := f.s.Suggest("root")
	if err != nil || len(found) != 1 || found[0].Folder != f.next {
		t.Fatalf("%+v %v", found, err)
	}
	f.s.Protect(filepath.Dir(f.old))
	if found, err = f.s.Suggest("root"); err != nil || len(found) != 0 {
		t.Fatalf("searched home: %+v %v", found, err)
	}
}
