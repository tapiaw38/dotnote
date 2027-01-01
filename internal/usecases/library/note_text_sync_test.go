package library

import (
	"strings"
	"testing"

	"dotnote/internal/domain"
)

func TestMergeTextRejectsOversizedMerge(t *testing.T) {
	base := NoteText{Title: "t", Body: "a\n" + strings.Repeat("m", domain.MaxNoteBytes-10) + "\nz"}
	current, edit := base, base
	current.Body = "long\n" + current.Body
	edit.Body += "\nlong"
	if len(current.Body) > domain.MaxNoteBytes || len(edit.Body) > domain.MaxNoteBytes {
		t.Fatal("inputs exceed limit")
	}
	if _, ok := mergeText(current, base, edit); ok {
		t.Fatal("oversized merge accepted")
	}
}

func TestMergeTextLines(t *testing.T) {
	tests := map[string]struct {
		base, current, edit NoteText
		want                NoteText
		ok                  bool
	}{
		"separate lines": {
			base:    NoteText{Title: "title", Body: "one\ntwo\nthree"},
			current: NoteText{Title: "title", Body: "ONE\ntwo\nthree"},
			edit:    NoteText{Title: "title", Body: "one\ntwo\nTHREE"},
			want:    NoteText{Title: "title", Body: "ONE\ntwo\nTHREE"},
			ok:      true,
		},
		"adjacent lines conflict": {
			base:    NoteText{Title: "title", Body: "one\ntwo\nthree"},
			current: NoteText{Title: "title", Body: "ONE\ntwo\nthree"},
			edit:    NoteText{Title: "title", Body: "one\nTWO\nthree"},
			want:    NoteText{Title: "title", Body: "one\nTWO\nthree"},
		},
		"title conflict": {
			base:    NoteText{Title: "title", Body: "body"},
			current: NoteText{Title: "current", Body: "body"},
			edit:    NoteText{Title: "edit", Body: "body"},
			want:    NoteText{Title: "current", Body: "body"},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			result, ok := mergeText(test.current, test.base, test.edit)
			if result != test.want || ok != test.ok {
				t.Fatalf("got %+v %v; want %+v %v", result, ok, test.want, test.ok)
			}
		})
	}
}
