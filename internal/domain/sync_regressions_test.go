package domain

import (
	"reflect"
	"strings"
	"testing"
)

func TestSyncTrashAndPermanentDeletion(t *testing.T) {
	base := Note{ID: "n", Title: "base", Body: "body", Status: NoteStatusActive}
	stamp := 1.0
	trashed := base.Clone()
	trashed.DeletedAt = &stamp
	editedTrash := trashed.Clone()
	editedTrash.Body = "changed"
	for name, test := range map[string]struct {
		local, remote            *Note
		deleted, trashed, upload bool
	}{
		"both trashed and edited":      {&trashed, &editedTrash, false, true, false},
		"both trashed local edit":      {&editedTrash, &trashed, false, true, true},
		"remote trash local permanent": {nil, &trashed, true, false, true},
		"local trash remote permanent": {&trashed, nil, true, false, false},
	} {
		t.Run(name, func(t *testing.T) {
			result := MergeSyncNote(&base, test.local, test.remote, "copy", 3)
			if (result.Note == nil) != test.deleted || result.NeedsUpload != test.upload || (result.Note != nil && (result.Note.DeletedAt != nil) != test.trashed) {
				t.Fatalf("unexpected %+v", result)
			}
		})
	}
}

func TestSyncRestoredNoteSurvivesPermanentDeletion(t *testing.T) {
	stamp := 1.0
	base := Note{ID: "n", Status: NoteStatusActive, DeletedAt: &stamp}
	local := base.Clone()
	local.DeletedAt = nil
	result := MergeSyncNote(&base, &local, nil, "copy", 2)
	if result.Note == nil || result.Note.DeletedAt != nil || !result.NeedsUpload {
		t.Fatalf("unexpected %+v", result)
	}
}

func TestSyncConflictCopyDoesNotInheritPrivateMetadata(t *testing.T) {
	base := Note{ID: "n", Status: NoteStatusActive}
	local := base.Clone()
	remote := base.Clone()
	local.Body, remote.Body = "local", "remote"
	local.Published = &Published{GistID: "gist"}
	local.Origin = &NoteOrigin{Client: "folder"}
	pinned, unread := true, true
	local.Pinned, local.AgentUnread = &pinned, &unread
	local.Revisions = []Revision{{Body: "history"}}
	result := MergeSyncNote(&base, &local, &remote, "copy", 42)
	if result.Copy == nil || result.Copy.Title != "Untitled note (conflicted copy)" || result.Copy.Published != nil || result.Copy.Origin != nil || result.Copy.Pinned != nil || result.Copy.AgentUnread != nil || result.Copy.Revisions != nil || !result.Copy.ConflictCopy || result.Copy.CreatedAt == nil || *result.Copy.CreatedAt != 42 {
		t.Fatalf("unexpected copy %+v", result.Copy)
	}
}

func TestSyncInitialIdenticalTextUnionsTags(t *testing.T) {
	local := Note{ID: "n", Title: "same", Body: "same", Tags: []string{"local", "common"}, Status: NoteStatusActive}
	remote := local.Clone()
	remote.Tags = []string{"remote", "common"}
	remote.Status = NoteStatusCompleted
	result := MergeSyncNote(nil, &local, &remote, "copy", 3)
	if result.Copy != nil || !result.NeedsUpload || result.Note == nil || result.Note.Status != NoteStatusCompleted || !reflect.DeepEqual(result.Note.Tags, []string{"remote", "common", "local"}) {
		t.Fatalf("unexpected %+v", result)
	}
}

func TestSyncTagOrder(t *testing.T) {
	for name, test := range map[string]struct{ base, local, remote, want []string }{
		"local only":  {[]string{"z", "a"}, []string{"z", "a", "b"}, []string{"z", "a"}, []string{"z", "a", "b"}},
		"remote only": {[]string{"z", "a"}, []string{"z", "a"}, []string{"z", "a", "c"}, []string{"z", "a", "c"}},
		"both":        {[]string{"z", "a"}, []string{"a", "b"}, []string{"z", "a", "c"}, []string{"a", "c", "b"}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := syncTags(test.base, test.local, test.remote); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("got %v want %v", got, test.want)
			}
		})
	}
}

func TestSyncMergeOverLimitCopiesLocal(t *testing.T) {
	base := Note{ID: "n", Title: "title", Status: NoteStatusActive, Body: "a\n" + strings.Repeat("m", MaxNoteBytes-10) + "\nz"}
	local, remote := base.Clone(), base.Clone()
	local.Body = "long\n" + local.Body
	remote.Body += "\nlong"
	if len(local.Body) > MaxNoteBytes || len(remote.Body) > MaxNoteBytes {
		t.Fatal("inputs exceed limit")
	}
	result := MergeSyncNote(&base, &local, &remote, "copy", 2)
	if result.Note == nil || result.Copy == nil || result.Note.Body != remote.Body || result.Copy.Body != local.Body {
		t.Fatal("expected conflict")
	}
}
