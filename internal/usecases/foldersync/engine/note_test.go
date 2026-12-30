package engine_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dotnote/internal/domain"
)

func TestSynchronizedMarkdownContainsNoOriginOrFolderPath(t *testing.T) {
	s, libsvc, folder, root := setup(t)
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	note := domain.Note{ID: "spec", NotebookID: &root, Title: "Spec", Body: "Markdown body", Tags: []string{}, Status: "Active", Origin: &domain.NoteOrigin{Client: "origin-agent-marker", Project: "origin-project-marker", Branch: "origin-branch-marker", Commit: "origin-commit-marker", At: 42}}
	if err := libsvc.CreateNote(note); err != nil {
		t.Fatal(err)
	}
	if err := s.SyncNow(); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(folder, "Spec.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{"origin-agent-marker", "origin-project-marker", "origin-branch-marker", "origin-commit-marker", folder} {
		if strings.Contains(string(content), marker) {
			t.Fatalf("synchronized note exposed %q: %s", marker, content)
		}
	}
	stored, err := libsvc.LoadLibrary()
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(stored.Notes[0])
	if err != nil || strings.Contains(string(encoded), folder) {
		t.Fatalf("stored note exposed folder path: %s, %v", encoded, err)
	}
}

func TestSyncNoteWritesOnlyAuthorizedRevisionAndChecksConflict(t *testing.T) {
	s, libsvc, folder, root := setup(t)
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	lib, err := libsvc.LoadLibrary()
	if err != nil {
		t.Fatal(err)
	}
	if len(lib.Notes) != 0 {
		t.Fatal("unexpected fixture")
	}
	if err := libsvc.CreateNote(domain.Note{ID: "spec", NotebookID: &root, Title: "Spec", Body: "v1", Tags: []string{}, Status: "Active", Origin: &domain.NoteOrigin{Client: "Codex", Project: "repo-name", Branch: "main", Commit: "abcdef0", At: 42}}); err != nil {
		t.Fatal(err)
	}
	if err := s.SyncNow(); err != nil {
		t.Fatal(err)
	}
	lib, _ = libsvc.LoadLibrary()
	path := filepath.Join(folder, "Spec.md")
	if body, err := os.ReadFile(path); err != nil || string(body) != "v1" {
		t.Fatalf("initial export %q %v", body, err)
	} else if string(body) == "repo-name" || filepath.IsAbs(string(body)) {
		t.Fatalf("origin or path leaked into synchronized note %q", body)
	}
	if _, err := s.SyncNote("spec", lib.Notes[0].UpdatedAt, func() bool { return false }); err == nil {
		t.Fatal("revoked authorization wrote")
	}
	if err := libsvc.UpdateNoteBody("spec", "v2"); err != nil {
		t.Fatal(err)
	}
	lib, _ = libsvc.LoadLibrary()
	if _, err := s.SyncNote("spec", lib.Notes[0].UpdatedAt-1, nil); err == nil {
		t.Fatal("stale revision accepted")
	}
	if rel, err := s.SyncNote("spec", lib.Notes[0].UpdatedAt, func() bool { return true }); err != nil || rel != "Spec.md" {
		t.Fatalf("sync %q %v", rel, err)
	}
	if body, _ := os.ReadFile(path); string(body) != "v2" {
		t.Fatalf("written body %q", body)
	}
	if rel, err := s.SyncNote("spec", lib.Notes[0].UpdatedAt, nil); err != nil || rel != "Spec.md" {
		t.Fatalf("already synced note not confirmed: %q %v", rel, err)
	}
	if err := os.WriteFile(path, []byte("external conflict"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SyncNote("spec", lib.Notes[0].UpdatedAt, nil); err == nil {
		t.Fatal("external conflict overwritten")
	}
}
