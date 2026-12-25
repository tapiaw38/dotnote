package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestResolveLegacyProfile(t *testing.T) {
	t.Run("moves legacy", func(t *testing.T) {
		base := t.TempDir()
		legacy := filepath.Join(base, "Margen")
		current := filepath.Join(base, "Dotnote")
		if err := os.Mkdir(legacy, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(legacy, "notes.json"), []byte("data"), 0o600); err != nil {
			t.Fatal(err)
		}
		profile := Profile{Dir: current, LegacyDir: legacy}
		if err := profile.MigrateLegacy(); err != nil {
			t.Fatal(err)
		}
		if profile.Dir != current {
			t.Fatalf("profile = %q", profile.Dir)
		}
		if _, err := os.Stat(filepath.Join(current, "notes.json")); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("both exist uses Dotnote untouched", func(t *testing.T) {
		base := t.TempDir()
		legacy := filepath.Join(base, "Margen")
		current := filepath.Join(base, "Dotnote")
		if err := os.Mkdir(legacy, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(current, 0o700); err != nil {
			t.Fatal(err)
		}
		profile := Profile{Dir: current, LegacyDir: legacy}
		if err := profile.MigrateLegacy(); err != nil {
			t.Fatal(err)
		}
		if profile.Dir != current {
			t.Fatalf("profile = %q", profile.Dir)
		}
		if _, err := os.Stat(legacy); err != nil {
			t.Fatal("Margen was changed")
		}
	})
	t.Run("failed move uses Margen", func(t *testing.T) {
		base := t.TempDir()
		legacy := filepath.Join(base, "Margen")
		current := filepath.Join(base, "Dotnote")
		if err := os.Mkdir(legacy, 0o700); err != nil {
			t.Fatal(err)
		}
		old := renameProfile
		renameProfile = func(string, string) error { return errors.New("simulated failure") }
		defer func() { renameProfile = old }()
		profile := Profile{Dir: current, LegacyDir: legacy}
		if err := profile.MigrateLegacy(); err != nil {
			t.Fatal(err)
		}
		if profile.Dir != legacy {
			t.Fatalf("profile = %q, want Margen", profile.Dir)
		}
	})
}

func TestInstanceIDIsStableAndProfileSpecific(t *testing.T) {
	first := (Profile{Dir: "/tmp/profile-a"}).InstanceID()
	if first != (Profile{Dir: "/tmp/profile-a"}).InstanceID() {
		t.Fatal("instance id changed for the same profile")
	}
	if first == (Profile{Dir: "/tmp/profile-b"}).InstanceID() {
		t.Fatal("different profiles share an instance id")
	}
}
