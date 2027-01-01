package domain

import (
	"math/rand"
	"strings"
	"testing"
)

func TestMergeSyncNote(t *testing.T) {
	base := Note{ID: "n", Title: "base", Body: "one\ntwo\nthree\n", Status: NoteStatusActive, UpdatedAt: 1}
	change := func(title, body string) *Note {
		n := base.Clone()
		n.Title, n.Body, n.UpdatedAt = title, body, 2
		return &n
	}
	trash := base.Clone()
	deletedAt := 3.0
	trash.DeletedAt = &deletedAt
	tests := map[string]struct {
		base, local, remote   *Note
		title, body           string
		deleted, copy, upload bool
	}{
		"local edit":              {&base, change("local", base.Body), &base, "local", base.Body, false, false, true},
		"remote edit":             {&base, &base, change("remote", base.Body), "remote", base.Body, false, false, false},
		"separate fields":         {&base, change("local", base.Body), change("base", "remote"), "local", "remote", false, false, true},
		"title conflict":          {&base, change("local", base.Body), change("remote", base.Body), "remote", base.Body, false, true, false},
		"body conflict":           {&base, change("base", "local"), change("base", "remote"), "base", "remote", false, true, false},
		"edit versus trash":       {&base, change("local", base.Body), &trash, "local", base.Body, false, false, true},
		"edit versus delete":      {&base, change("local", base.Body), nil, "local", base.Body, false, false, true},
		"delete versus unchanged": {&base, nil, &base, "", "", true, false, true},
		"unchanged versus delete": {&base, &base, nil, "", "", true, false, false},
		"initial local":           {nil, &base, nil, "base", base.Body, false, false, true},
		"initial remote":          {nil, nil, &base, "base", base.Body, false, false, false},
		"initial same":            {nil, &base, &base, "base", base.Body, false, false, false},
		"initial conflict":        {nil, change("local", base.Body), &base, "base", base.Body, false, true, false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			result := MergeSyncNote(test.base, test.local, test.remote, "copy", 4)
			if (result.Note == nil) != test.deleted || (result.Copy != nil) != test.copy || result.NeedsUpload != test.upload {
				t.Fatalf("unexpected result: %+v", result)
			}
			if result.Note != nil && (result.Note.Title != test.title || result.Note.Body != test.body || result.Note.DeletedAt != nil) {
				t.Fatalf("unexpected note: %+v", result.Note)
			}
		})
	}
}

func TestMergeSyncNoteConverges(t *testing.T) {
	base := Note{ID: "id", Title: "old", Body: "a\nb\nc\n", Status: NoteStatusActive, UpdatedAt: 1}
	local := base.Clone()
	remote := base.Clone()
	local.Title, local.UpdatedAt = "new", 2
	remote.Body, remote.UpdatedAt = "A\nb\nc\n", 3
	first := MergeSyncNote(&base, &local, &remote, "copy1", 4)
	if first.Note == nil || !first.NeedsUpload || first.Copy != nil || len(first.Note.Revisions) != 1 {
		t.Fatalf("first merge: %+v", first)
	}
	second := MergeSyncNote(&base, &remote, first.Note, "copy2", 5)
	if second.NeedsUpload || second.Copy != nil || second.Note == nil || !SyncNoteEqual(*second.Note, *first.Note) {
		t.Fatalf("second merge: %+v", second)
	}
}

func TestMergeSyncNoteRandomTextPreserved(t *testing.T) {
	rng := rand.New(rand.NewSource(53))
	for i := 0; i < 100; i++ {
		base := Note{ID: "n", Title: "note", Body: "a\nb\nc\nd\ne\n", Status: NoteStatusActive}
		local, remote := base.Clone(), base.Clone()
		local.Body = strings.Replace(local.Body, "b\n", strings.Repeat("L", rng.Intn(10)+1)+"\n", 1)
		remoteLine := strings.Repeat("R", rng.Intn(10)+1)
		remoteTarget := "d\n"
		if rng.Intn(2) == 0 {
			remoteTarget = "b\n"
		}
		remote.Body = strings.Replace(remote.Body, remoteTarget, remoteLine+"\n", 1)
		result := MergeSyncNote(&base, &local, &remote, "copy", 1)
		if result.Note == nil {
			t.Fatal("note was deleted")
		}
		retained := result.Note.Body
		for _, revision := range result.Note.Revisions {
			retained += revision.Body
		}
		if result.Copy != nil {
			retained += result.Copy.Body
		}
		localLine := strings.TrimSpace(local.Body[2:strings.Index(local.Body, "\nc")])
		if !strings.Contains(retained, localLine) || !strings.Contains(retained, remoteLine) {
			t.Fatalf("lost text: %+v", result)
		}
	}
}

func TestRepairSyncReferences(t *testing.T) {
	a, b, missing := "a", "b", "missing"
	lib := Library{Notebooks: []Notebook{{ID: a, ParentID: &b}, {ID: b, ParentID: &a}, {ID: "c", ParentID: &missing}}, Notes: []Note{{ID: "n", NotebookID: &missing}}}
	lib.RepairSyncReferences()
	for _, book := range lib.Notebooks {
		if book.ParentID != nil {
			t.Fatalf("cycle or missing parent remains: %+v", book)
		}
	}
	if lib.Notes[0].NotebookID != nil {
		t.Fatal("missing notebook remains")
	}
}
