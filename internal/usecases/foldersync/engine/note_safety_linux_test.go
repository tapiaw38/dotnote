package engine_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSyncNoteWriteFailureIsNotRecordedAsSynced(t *testing.T) {
	s, lib, folder, root := setup(t)
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	updated := addNote(t, lib, "spec", root, "Spec", "v1")
	if err := os.Chmod(folder, 0500); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(folder, 0700) }()
	_, err := s.SyncNote("spec", updated, nil)
	if err == nil {
		t.Fatal("unwritable folder confirmed")
	}
	if strings.Contains(err.Error(), folder) {
		t.Errorf("error exposes the folder path: %v", err)
	}
	if len(s.Status()[0].Files) != 0 {
		t.Errorf("recorded as synced: %v", s.Status()[0].Files)
	}
	if err := os.Chmod(folder, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SyncNote("spec", updated, nil); err != nil || content(t, filepath.Join(folder, "Spec.md")) != "v1" {
		t.Fatalf("retry failed: %v", err)
	}
}
