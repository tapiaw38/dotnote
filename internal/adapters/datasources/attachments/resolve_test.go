package attachments

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestResolveDoesNotChangeStrictReads(t *testing.T) {
	profile := t.TempDir()
	store := New(profile)
	original := []byte("original-bytes")
	copyBytes := []byte("compressed-copy")
	source, _, err := store.Add("photo.bin", original)
	if err != nil {
		t.Fatal(err)
	}
	stored, _, err := store.Add("photo.bin", copyBytes)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(profile, "attachments", source)); err != nil {
		t.Fatal(err)
	}
	lookup := func(id string) (string, bool, error) {
		if id == source {
			return stored, true, nil
		}
		return "", false, nil
	}
	if store.Has(source) {
		t.Fatal("has followed alias")
	}
	if _, err := store.Read(source); err == nil {
		t.Fatal("read followed alias")
	}
	if err := store.Verify(source, copyBytes); err == nil {
		t.Fatal("verify followed alias")
	}
	real, aliased, err := ResolveCited(store, lookup, source)
	if err != nil || !aliased || real != stored {
		t.Fatalf("%s %v %v", real, aliased, err)
	}
	data, err := store.Read(real)
	if err != nil || !bytes.Equal(data, copyBytes) {
		t.Fatal(err)
	}
	if err := store.Put(source, original); err != nil {
		t.Fatal(err)
	}
	real, aliased, err = ResolveCited(store, lookup, source)
	if err != nil || aliased || real != source {
		t.Fatalf("original ignored %s %v %v", real, aliased, err)
	}
}
