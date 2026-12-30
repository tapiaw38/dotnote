package gitrepo

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestReadRepositoryContexts(t *testing.T) {
	root := t.TempDir()
	main := createRepository(t, filepath.Join(root, "main-project"))
	commitFile(t, main)
	git(t, main, "branch", "feature/reader")
	git(t, main, "checkout", "feature/reader")

	tests := map[string]struct {
		directory string
		branch    string
		project   string
	}{
		"branch":    {main, "feature/reader", "main-project"},
		"subfolder": {filepath.Join(main, "nested"), "feature/reader", "main-project"},
	}
	if err := os.Mkdir(filepath.Join(main, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			info, ok := Read(test.directory)
			if !ok || info.Project != test.project || info.Branch != test.branch || info.Commit == "" {
				t.Fatalf("Read() = %#v, %v", info, ok)
			}
		})
	}

	t.Run("packed refs", func(t *testing.T) {
		git(t, main, "pack-refs", "--all")
		info, ok := Read(main)
		if !ok || info.Branch != "feature/reader" || info.Commit == "" {
			t.Fatalf("Read() = %#v, %v", info, ok)
		}
	})

	t.Run("detached commit", func(t *testing.T) {
		git(t, main, "checkout", "--detach")
		info, ok := Read(main)
		if !ok || info.Branch != "" || info.Commit == "" {
			t.Fatalf("Read() = %#v, %v", info, ok)
		}
	})

	t.Run("worktree", func(t *testing.T) {
		worktree := filepath.Join(root, "linked-worktree")
		git(t, main, "worktree", "add", "-b", "worktree/branch", worktree)
		info, ok := Read(worktree)
		if !ok || info.Project != "main-project" || info.Branch != "worktree/branch" {
			t.Fatalf("Read() = %#v, %v", info, ok)
		}
	})

	t.Run("submodule", func(t *testing.T) {
		source := createRepository(t, filepath.Join(root, "submodule-source"))
		commitFile(t, source)
		super := createRepository(t, filepath.Join(root, "super-project"))
		git(t, super, "-c", "protocol.file.allow=always", "submodule", "add", source, "vendor/child")
		info, ok := Read(filepath.Join(super, "vendor", "child"))
		if !ok || info.Project != "child" || info.Branch == "" {
			t.Fatalf("Read() = %#v, %v", info, ok)
		}
	})

	t.Run("unborn repository", func(t *testing.T) {
		empty := createRepository(t, filepath.Join(root, "empty-project"))
		info, ok := Read(empty)
		if !ok || info.Project != "empty-project" || info.Branch == "" || info.Commit != "" {
			t.Fatalf("Read() = %#v, %v", info, ok)
		}
	})

	t.Run("damaged metadata", func(t *testing.T) {
		damaged := filepath.Join(root, "damaged")
		if err := os.MkdirAll(filepath.Join(damaged, ".git"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(damaged, ".git", "HEAD"), []byte("invalid"), 0600); err != nil {
			t.Fatal(err)
		}
		info, ok := Read(damaged)
		if !ok || info.Branch != "" || info.Commit != "" {
			t.Fatalf("Read() = %#v, %v", info, ok)
		}
	})

	t.Run("symbolic directory", func(t *testing.T) {
		link := filepath.Join(root, "repository-link")
		if err := os.Symlink(main, link); err != nil {
			t.Fatal(err)
		}
		info, ok := Read(filepath.Join(link, "nested"))
		if !ok || info.Branch != "" {
			t.Fatalf("Read() = %#v, %v", info, ok)
		}
	})
}

func createRepository(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	git(t, path, "init", "-q")
	git(t, path, "config", "user.email", "reader@example.test")
	git(t, path, "config", "user.name", "Reader")
	return path
}

func commitFile(t *testing.T, repository string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(repository, "note.txt"), []byte("content"), 0600); err != nil {
		t.Fatal(err)
	}
	git(t, repository, "add", "note.txt")
	git(t, repository, "commit", "-qm", "initial")
}

func git(t *testing.T, directory string, arguments ...string) {
	t.Helper()
	command := exec.Command("git", arguments...)
	command.Dir = directory
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", arguments, err, output)
	}
}
