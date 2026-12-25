package backupfiles

import (
	"dotnote/internal/platform/fsutil/fsutiltest"
	"os"
	"path/filepath"
	"testing"
)

func TestBackupReadWriteAndRecovery(t *testing.T) {
	dir := t.TempDir()
	s := New()
	path := filepath.Join(dir, "nested", "backup.json")
	if err := s.WriteBackup(path, []byte("data"), false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReadBackup(path, 3); err == nil {
		t.Fatal("expected limit error")
	}
	got, err := s.ReadBackup(path, 4)
	if err != nil || string(got) != "data" {
		t.Fatalf("%q %v", got, err)
	}
	if err := s.WriteBackup(path, []byte("new"), false); err == nil {
		t.Fatal("expected no-overwrite error")
	}
	recovery, err := s.WriteRecovery(dir, "before-restore", []byte("old"))
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(recovery); err != nil || string(b) != "old" {
		t.Fatalf("%q %v", b, err)
	}
}
func TestReadRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	fsutiltest.Symlink(t, target, link)
	if _, err := New().ReadBackup(link, 100); err == nil {
		t.Fatal("expected symlink rejection")
	}
}
