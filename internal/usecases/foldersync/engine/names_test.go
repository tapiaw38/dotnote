package engine_test

import (
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/domain"
)

func TestSyncKeepsNotesBoundToTheirFiles(t *testing.T) {
	s, lib, folder, root := setup(t)
	files := boundFiles
	for name, body := range files {
		path := filepath.Join(folder, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	check := func(step string) []domain.Note {
		t.Helper()
		for range 4 {
			if err := s.SyncNow(); err != nil {
				t.Fatal(err)
			}
		}
		data, err := lib.LoadLibrary()
		if err != nil {
			t.Fatal(err)
		}
		if len(data.Notes) != len(files) {
			t.Fatalf("%s: %d notes for %d files", step, len(data.Notes), len(files))
		}
		count := 0
		_ = filepath.WalkDir(folder, func(_ string, entry os.DirEntry, _ error) error {
			if !entry.IsDir() {
				count++
			}
			return nil
		})
		if count != len(files) {
			t.Fatalf("%s: %d files on disk, want %d", step, count, len(files))
		}
		return data.Notes
	}
	for _, note := range check("import") {
		if note.Body == "plain" {
			if err := lib.UpdateLibrary(func(data *domain.Library) error {
				for i := range data.Notes {
					if data.Notes[i].ID == note.ID {
						data.Notes[i].Title = "Renamed"
						data.Notes[i].Body = "plain, edited"
					}
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
		}
	}
	check("rename")
	if got := content(t, filepath.Join(folder, "Plain.md")); got != "plain, edited" {
		t.Fatalf("renamed note no longer written to its file: %q", got)
	}
	for _, note := range check("after rename") {
		updated := note.UpdatedAt
		if _, err := s.SyncNote(note.ID, updated, nil); err != nil {
			t.Fatalf("%s: %v", note.Title, err)
		}
	}
	check("after explicit sync")
}
