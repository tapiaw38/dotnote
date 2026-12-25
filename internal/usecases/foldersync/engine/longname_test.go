package engine_test

import (
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

var longTitle = strings.Repeat("a", 99) + "ñandú"

func files(t *testing.T, folder string) []string {
	t.Helper()
	entries, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestLongTitleGivesAValidFileName(t *testing.T) {
	s, lib, folder, root := setup(t)
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	addNote(t, lib, "n", root, longTitle, "one")
	syncTimes(t, s, 3)
	names := files(t, folder)
	if len(names) != 1 || !utf8.ValidString(names[0]) || names[0] != strings.Repeat("a", 99)+".md" {
		t.Fatalf("names %q", names)
	}
	if noteCount(t, lib) != 1 {
		t.Fatal("duplicated")
	}
}
