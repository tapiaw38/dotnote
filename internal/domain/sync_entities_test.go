package domain

import (
	"reflect"
	"testing"
)

func TestMergeSyncNotebooks(t *testing.T) {
	base := Notebook{ID: "book", Name: "base"}
	local := base.Clone()
	local.Name = "local"
	remote := base.Clone()
	icon := "star"
	remote.Icon = &icon
	conflicting := remote.Clone()
	conflicting.Name = "remote"
	tests := map[string]struct {
		base, local, remote   *Notebook
		name                  string
		deleted, copy, upload bool
	}{
		"local":              {&base, &local, &base, "local", false, false, true},
		"remote":             {&base, &base, &remote, "base", false, false, false},
		"different fields":   {&base, &local, &remote, "local", false, false, true},
		"same field":         {&base, &local, &conflicting, "remote", false, false, false},
		"local delete":       {&base, nil, &base, "", true, false, true},
		"remote delete":      {&base, &base, nil, "", true, false, false},
		"edit versus delete": {&base, &local, nil, "local", false, false, true},
		"initial local":      {nil, &local, nil, "local", false, false, true},
		"initial remote":     {nil, nil, &remote, "base", false, false, false},
		"initial same":       {nil, &base, &base, "base", false, false, false},
		"initial different":  {nil, &local, &remote, "base", false, false, false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			result := MergeSyncNotebook(test.base, test.local, test.remote, "copy")
			if (result.Notebook == nil) != test.deleted || result.NeedsUpload != test.upload {
				t.Fatalf("unexpected result %+v", result)
			}
			if result.Notebook != nil && result.Notebook.Name != test.name {
				t.Fatalf("unexpected name %s", result.Notebook.Name)
			}
		})
	}
}

func TestMergeSyncTemplates(t *testing.T) {
	base := Template{ID: "t", Title: "base"}
	local := base.Clone()
	local.Title = "local"
	remote := base.Clone()
	remote.Title = "remote"
	tests := map[string]struct {
		base, local, remote   *Template
		title                 string
		deleted, copy, upload bool
	}{
		"local":              {&base, &local, &base, "local", false, false, true},
		"remote":             {&base, &base, &remote, "remote", false, false, false},
		"both":               {&base, &local, &remote, "remote", false, true, false},
		"both identical":     {&base, &local, &local, "local", false, false, false},
		"local delete":       {&base, nil, &base, "", true, false, true},
		"remote delete":      {&base, &base, nil, "", true, false, false},
		"edit versus delete": {&base, &local, nil, "local", false, false, true},
		"initial local":      {nil, &local, nil, "local", false, false, true},
		"initial remote":     {nil, nil, &remote, "remote", false, false, false},
		"initial same":       {nil, &base, &base, "base", false, false, false},
		"initial different":  {nil, &local, &remote, "remote", false, true, false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			result := MergeSyncTemplate(test.base, test.local, test.remote, "copy")
			if (result.Template == nil) != test.deleted || (result.Copy != nil) != test.copy || result.NeedsUpload != test.upload {
				t.Fatalf("unexpected result %+v", result)
			}
			if result.Template != nil && result.Template.Title != test.title {
				t.Fatalf("unexpected title %s", result.Template.Title)
			}
		})
	}
}

func TestMergeSyncNoteTagsAndLocalMetadata(t *testing.T) {
	unread := true
	base := Note{ID: "n", Title: "old", Body: "old", Status: NoteStatusActive, Tags: []string{"remove", "keep"}}
	local := base.Clone()
	local.Tags = []string{"keep", "local"}
	local.AgentUnread = &unread
	local.Revisions = []Revision{{Title: "older"}}
	remote := base.Clone()
	remote.Title = "new"
	remote.Tags = []string{"remove", "keep", "remote"}
	result := MergeSyncNote(&base, &local, &remote, "copy", 10)
	if result.Note == nil || !reflect.DeepEqual(result.Note.Tags, []string{"keep", "remote", "local"}) || result.Note.AgentUnread == nil || !*result.Note.AgentUnread {
		t.Fatalf("unexpected result %+v", result.Note)
	}
	if len(result.Note.Revisions) != 2 || result.Note.Revisions[0].Title != "old" || result.Note.Revisions[1].Title != "older" {
		t.Fatalf("unexpected revisions %+v", result.Note.Revisions)
	}
}
