package engine_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var boundFiles = map[string]string{"a - b.md": "colon", "upper.MD": "upper", "long.markdown": "long", "why/q.md": "nested", "Plain.md": "plain"}

func TestReservedTitlesBecomeValidFileNames(t *testing.T) {
	tests := map[string]string{"CON": "_CON.md", "nul": "_nul.md", "Com1": "_Com1.md", "Console": "Console.md"}
	for title, want := range tests {
		t.Run(title, func(t *testing.T) {
			s, lib, folder, root := setup(t)
			_, err := s.Enable(folder, root, nil)
			assert.NoError(t, err)
			addNote(t, lib, "n", root, title, "body")
			syncTimes(t, s, 3)
			assert.Equal(t, []string{want}, files(t, folder))
			assert.Equal(t, 1, noteCount(t, lib))
		})
	}
}

func renameFile(t *testing.T, from, to string) {
	t.Helper()
	assert.NoError(t, os.Rename(from, to))
}

func TestNamesThatDifferOnlyInCaseShareOneFile(t *testing.T) {
	tests := map[string]struct {
		file      string
		notes     map[string]string
		conflicts int
	}{
		"when two titles differ in case": {notes: map[string]string{"Spec": "upper", "spec": "lower"}},
		"when a file already exists":     {file: "Readme.md", notes: map[string]string{"readme": "from dotnote"}, conflicts: 1},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			s, lib, folder, root := setup(t)
			if tc.file != "" {
				write(t, filepath.Join(folder, tc.file), "from disk")
			}
			for title, body := range tc.notes {
				addNote(t, lib, title, root, title, body)
			}
			_, err := s.Enable(folder, root, nil)
			assert.NoError(t, err)
			syncTimes(t, s, 4)
			data, err := lib.LoadLibrary()
			require.NoError(t, err)
			found := map[string]string{}
			for _, note := range data.Notes {
				found[note.Title] = note.Body
			}
			assert.Equal(t, tc.notes, found)
			names := files(t, folder)
			require.Len(t, names, 1)
			if tc.file != "" {
				assert.Equal(t, "from disk", content(t, filepath.Join(folder, tc.file)))
			}
			assert.Equal(t, tc.conflicts, s.Status()[0].Conflicts)
		})
	}
}

func TestCaseOnlyRenameKeepsOneNote(t *testing.T) {
	tests := map[string]func(t *testing.T, folder string, rename func(string)){
		"when the note is renamed": func(_ *testing.T, _ string, rename func(string)) { rename("Spec") },
		"when the file is renamed": func(t *testing.T, folder string, _ func(string)) {
			renameFile(t, filepath.Join(folder, "spec.md"), filepath.Join(folder, "SPEC.md"))
		},
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			s, lib, folder, root := setup(t)
			_, err := s.Enable(folder, root, nil)
			assert.NoError(t, err)
			addNote(t, lib, "n", root, "spec", "v1")
			syncTimes(t, s, 3)
			change(t, folder, func(title string) { assert.NoError(t, lib.UpdateNote("n", title, "v1")) })
			syncTimes(t, s, 4)
			assert.NoError(t, lib.UpdateNoteBody("n", "v2"))
			syncTimes(t, s, 4)
			assert.Equal(t, 1, noteCount(t, lib))
			names := files(t, folder)
			assert.Len(t, names, 1)
			assert.Equal(t, "v2", content(t, filepath.Join(folder, names[0])))
			assert.Zero(t, s.Status()[0].Conflicts)
		})
	}
}
