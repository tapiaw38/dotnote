package agentproposals

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStorePersistsPrivateProposalFile(t *testing.T) {
	profile := t.TempDir()
	store := New(profile)
	if err := store.Save([]byte("proposal")); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(profile, "agent-proposals.json")
	data, err := store.Load()
	if err != nil || string(data) != "proposal" {
		t.Fatalf("Load() = %q, %v", data, err)
	}
	assertPrivate(t, path)
	if err := store.Save([]byte("replacement")); err != nil {
		t.Fatal(err)
	}
	if data, err = New(profile).Load(); err != nil || string(data) != "replacement" {
		t.Fatalf("Load() after replacing = %q, %v", data, err)
	}
	assertPrivate(t, path)
	if err := store.Clear(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("proposal file remains: %v", err)
	}
}
