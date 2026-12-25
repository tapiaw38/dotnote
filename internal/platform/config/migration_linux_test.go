package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLegacyMigrationHappensUnderLegacyLock(t *testing.T) {
	base := t.TempDir()
	legacy := filepath.Join(base, "Margen")
	current := filepath.Join(base, "Dotnote")
	if err := os.Mkdir(legacy, 0o700); err != nil {
		t.Fatal(err)
	}
	profile := Profile{Dir: current, LegacyDir: legacy}
	lock, err := profile.TryAcquireLock()
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err := profile.MigrateLegacy(); err != nil {
		t.Fatal(err)
	}
	if profile.Dir != current {
		t.Fatalf("profile directory = %q", profile.Dir)
	}
	if second, err := (Profile{Dir: current}).TryAcquireLock(); err == nil {
		second.Close()
		t.Fatal("migration dropped the held profile lock")
	}
}
