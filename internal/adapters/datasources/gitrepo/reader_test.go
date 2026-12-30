package gitrepo

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadRepositoryContexts(t *testing.T) {
	tests := map[string]struct {
		setup   func(*testing.T, string) string
		project string
		branch  string
		commit  bool
		found   bool
	}{
		"branch":              {setup: committedRepo("project", "main"), project: "project", branch: "main", commit: true, found: true},
		"branch with slashes": {setup: branchRepo("feature/reader/deep"), project: "project", branch: "feature/reader/deep", commit: true, found: true},
		"packed refs":         {setup: packedRepo, project: "project", branch: "main", commit: true, found: true},
		"detached commit":     {setup: detachedRepo, project: "project", commit: true, found: true},
		"subfolder":           {setup: nestedRepoFolder, project: "project", branch: "main", commit: true, found: true},
		"unborn repository":   {setup: emptyRepo, project: "project", branch: "main", found: true},
		"reftable marker":     {setup: reftableRepo, project: "project", found: true},
		"damaged git file":    {setup: damagedGitFile, found: false},
		"oversized head":      {setup: oversizedHead, found: false},
		"symbolic directory":  {setup: linkedRepo, project: "project", branch: "main", commit: true, found: true},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			directory := test.setup(t, t.TempDir())
			info, found := Read(directory)
			require.Equal(t, test.found, found)
			if !found {
				return
			}
			require.Equal(t, test.project, info.Project)
			require.Equal(t, test.branch, info.Branch)
			if test.commit {
				require.Len(t, info.Commit, 40)
			} else {
				require.Empty(t, info.Commit)
			}
		})
	}
}

func TestReadSymbolicDirectoryPreservesRepositoryIdentity(t *testing.T) {
	root := t.TempDir()
	repository := committedRepo("project", "main")(t, root)
	link := filepath.Join(root, "project-link")
	require.NoError(t, os.Symlink(repository, link))

	info, found := Read(link)
	require.True(t, found)
	require.Equal(t, "project", info.Project)
	require.Equal(t, gitOutput(t, repository, "rev-parse", "HEAD"), info.Commit)
}

func TestReadSubmoduleInsideWorktree(t *testing.T) {
	root := t.TempDir()
	source := committedRepo("source", "main")(t, root)
	super := committedRepo("super", "main")(t, root)
	worktree := filepath.Join(root, "super-wt")
	git(t, super, "worktree", "add", "-b", "work", worktree)
	git(t, worktree, "-c", "protocol.file.allow=always", "submodule", "add", source, "mod")

	info, found := Read(filepath.Join(worktree, "mod"))
	require.True(t, found)
	require.Equal(t, "mod", info.Project)
	require.Equal(t, "main", info.Branch)
	require.Len(t, info.Commit, 40)
}

func TestReadNestedSubmoduleProjectNames(t *testing.T) {
	tests := map[string]struct {
		setup   func(*testing.T, string) string
		project string
	}{
		"main repository":                     {setup: nestedSubmodule(false), project: "child"},
		"worktree":                            {setup: nestedSubmodule(true), project: "child"},
		"path contains modules and worktrees": {setup: repositoryInNamedDirectories, project: "project"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			info, found := Read(test.setup(t, t.TempDir()))
			require.True(t, found)
			require.Equal(t, test.project, info.Project)
		})
	}
}

func nestedSubmodule(useWorktree bool) func(*testing.T, string) string {
	return func(t *testing.T, root string) string {
		source := committedRepo("source", "main")(t, root)
		super := committedRepo("super-project", "main")(t, root)
		if useWorktree {
			worktree := filepath.Join(root, "super-wt")
			git(t, super, "worktree", "add", "-b", "work", worktree)
			super = worktree
		}
		git(t, super, "-c", "protocol.file.allow=always", "submodule", "add", source, "libs/child")
		return filepath.Join(super, "libs", "child")
	}
}

func repositoryInNamedDirectories(t *testing.T, root string) string {
	path := filepath.Join(root, "modules", "worktrees")
	require.NoError(t, os.MkdirAll(path, 0700))
	return committedRepo("project", "main")(t, path)
}

func TestReadStopsAtResolvedHomeBoundary(t *testing.T) {
	root := t.TempDir()
	repository := committedRepo("outside", "main")(t, root)
	home := filepath.Join(root, "home")
	inside := filepath.Join(home, "nested")
	require.NoError(t, os.MkdirAll(inside, 0700))
	link := filepath.Join(root, "home-link")
	require.NoError(t, os.Symlink(home, link))
	t.Setenv("HOME", link)
	t.Setenv("USERPROFILE", link)

	info, found := Read(inside)
	require.False(t, found)
	require.Empty(t, info.Project)
	_, err := os.Stat(repository)
	require.NoError(t, err)
}

func committedRepo(name, branch string) func(*testing.T, string) string {
	return func(t *testing.T, root string) string {
		t.Helper()
		repository := filepath.Join(root, name)
		require.NoError(t, os.MkdirAll(repository, 0700))
		git(t, repository, "init", "-q", "-b", branch)
		git(t, repository, "config", "user.email", "reader@example.test")
		git(t, repository, "config", "user.name", "Reader")
		require.NoError(t, os.WriteFile(filepath.Join(repository, "note.txt"), []byte("content"), 0600))
		git(t, repository, "add", "note.txt")
		git(t, repository, "commit", "-qm", "initial")
		return repository
	}
}

func branchRepo(branch string) func(*testing.T, string) string {
	return func(t *testing.T, root string) string {
		repository := committedRepo("project", "main")(t, root)
		git(t, repository, "checkout", "-qb", branch)
		return repository
	}
}

func packedRepo(t *testing.T, root string) string {
	repository := committedRepo("project", "main")(t, root)
	git(t, repository, "pack-refs", "--all")
	return repository
}

func detachedRepo(t *testing.T, root string) string {
	repository := committedRepo("project", "main")(t, root)
	git(t, repository, "checkout", "--detach")
	return repository
}

func nestedRepoFolder(t *testing.T, root string) string {
	repository := committedRepo("project", "main")(t, root)
	folder := filepath.Join(repository, "nested")
	require.NoError(t, os.Mkdir(folder, 0700))
	return folder
}

func emptyRepo(t *testing.T, root string) string {
	repository := filepath.Join(root, "project")
	require.NoError(t, os.MkdirAll(repository, 0700))
	git(t, repository, "init", "-q", "-b", "main")
	return repository
}

func reftableRepo(t *testing.T, root string) string {
	repository := filepath.Join(root, "project")
	require.NoError(t, os.MkdirAll(repository, 0700))
	git(t, repository, "init", "-q", "--ref-format=reftable", "-b", "main")
	return repository
}

func damagedGitFile(t *testing.T, root string) string {
	repository := filepath.Join(root, "project")
	require.NoError(t, os.MkdirAll(repository, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(repository, ".git"), []byte("broken"), 0600))
	return repository
}

func oversizedHead(t *testing.T, root string) string {
	repository := filepath.Join(root, "project")
	gitdir := filepath.Join(repository, ".git")
	require.NoError(t, os.MkdirAll(gitdir, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(gitdir, "HEAD"), []byte(strings.Repeat("x", maxMetadataSize+1)), 0600))
	return repository
}

func linkedRepo(t *testing.T, root string) string {
	repository := committedRepo("project", "main")(t, root)
	link := filepath.Join(root, "project-link")
	require.NoError(t, os.Symlink(repository, link))
	return link
}

func gitOutput(t *testing.T, directory string, arguments ...string) string {
	t.Helper()
	command := exec.Command("git", arguments...)
	command.Dir = directory
	command.Env = isolatedGitEnvironment()
	output, err := command.Output()
	if err != nil {
		t.Fatalf("git %v: %v", arguments, err)
	}
	return strings.TrimSpace(string(output))
}

func git(t *testing.T, directory string, arguments ...string) {
	t.Helper()
	command := exec.Command("git", arguments...)
	command.Dir = directory
	command.Env = isolatedGitEnvironment()
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", arguments, err, output)
	}
}

func isolatedGitEnvironment() []string {
	environment := []string{}
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "GIT_CONFIG_GLOBAL=") && !strings.HasPrefix(entry, "GIT_CONFIG_SYSTEM=") {
			environment = append(environment, entry)
		}
	}
	return append(environment, "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
}
