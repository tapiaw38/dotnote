package profilefiles

import (
	"path/filepath"
	"testing"
)

func TestStoreUsesProfileAndPrivateAtomicFiles(t *testing.T) {
	dir := t.TempDir()
	store := New(dir)
	if data, err := store.Read("ui-state.json"); err != nil || data != nil {
		t.Fatalf("empty read %q %v", data, err)
	}
	if err := store.Write("ui-state.json", []byte(`{"view":"notes"}`)); err != nil {
		t.Fatal(err)
	}
	data, err := store.Read("ui-state.json")
	if err != nil || string(data) != `{"view":"notes"}` {
		t.Fatalf("read %s %v", data, err)
	}
	assertPrivate(t, filepath.Join(dir, "ui-state.json"))
	if _, err := store.Read("notes.json"); err == nil {
		t.Fatal("unsupported document accepted")
	}
}
