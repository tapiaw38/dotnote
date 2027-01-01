package mobile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSetupTempCreatesDirectoryAndSetsTMPDIR(t *testing.T) {
	previous, had := os.LookupEnv("TMPDIR")
	t.Cleanup(func() {
		if had {
			_ = os.Setenv("TMPDIR", previous)
			return
		}
		_ = os.Unsetenv("TMPDIR")
	})
	dir := filepath.Join(t.TempDir(), "tmp")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(dir, "stale")
	if err := os.WriteFile(stale, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := setupTemp(dir); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatal("stale temp file kept")
	}
	if os.Getenv("TMPDIR") != dir {
		t.Fatal(os.Getenv("TMPDIR"))
	}
}
