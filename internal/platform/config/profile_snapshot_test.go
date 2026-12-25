package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSnapshotFirstUseCreatedOnce(t *testing.T) {
	profile := Profile{Dir: t.TempDir()}
	if err := os.WriteFile(filepath.Join(profile.Dir, "notes.json"), []byte("before"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(profile.Dir, "backups", "prior"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profile.Dir, "backups", "prior", "backup.json"), []byte("backup"), 0o600); err != nil {
		t.Fatal(err)
	}
	first, err := profile.SnapshotFirstUse()
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(first, "notes.json")); err != nil || string(data) != "before" {
		t.Fatalf("snapshot notes = %q, err = %v", data, err)
	}
	if data, err := os.ReadFile(filepath.Join(first, "backups", "prior", "backup.json")); err != nil || string(data) != "backup" {
		t.Fatalf("snapshot backup = %q, err = %v", data, err)
	}
	if err := os.WriteFile(filepath.Join(profile.Dir, "notes.json"), []byte("after"), 0o600); err != nil {
		t.Fatal(err)
	}
	second, err := profile.SnapshotFirstUse()
	if err != nil {
		t.Fatal(err)
	}
	if second != first {
		t.Fatalf("snapshot changed: %q != %q", second, first)
	}
	entries, err := os.ReadDir(filepath.Join(profile.Dir, "backups"))
	if err != nil {
		t.Fatal(err)
	}
	snapshots := 0
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "wails-first-run-") {
			snapshots++
		}
	}
	if snapshots != 1 {
		t.Fatalf("snapshot count = %d, want 1", snapshots)
	}
}
