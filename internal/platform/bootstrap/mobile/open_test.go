package mobile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type openSecrets struct{}

func (openSecrets) Get(string) (string, error) { return "", nil }
func (openSecrets) Set(string, string) error   { return nil }
func (openSecrets) Delete(string) error        { return nil }

func TestOpenNamesTheFailedStage(t *testing.T) {
	_, err := Open(t.TempDir(), "not-a-zone", openSecrets{}, nil)
	if err == nil || err.Error() != "time zone could not be loaded" {
		t.Fatal(err)
	}
	blocked := filepath.Join(t.TempDir(), "profile")
	if err := os.WriteFile(blocked, []byte("file"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = Open(blocked, "UTC", openSecrets{}, nil)
	if err == nil || err.Error() != "profile lock could not be acquired" || strings.Contains(err.Error(), blocked) {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "library.sqlite"), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err = Open(dir, "UTC", openSecrets{}, nil)
	if err == nil || err.Error() != "library could not be opened" || strings.Contains(err.Error(), dir) {
		t.Fatal(err)
	}
	session, err := Open(t.TempDir(), "UTC", openSecrets{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	_, err = Open(session.Profile, "UTC", openSecrets{}, nil)
	if err == nil || err.Error() != "profile lock could not be acquired" || strings.Contains(err.Error(), session.Profile) {
		t.Fatal(err)
	}
}
