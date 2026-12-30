package library_test

import (
	"context"
	"testing"
	"time"

	"dotnote/internal/domain"
	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/library/librarytest"
)

func fixture() (*librarytest.Service, *librarytest.Memory) {
	n := 0.0
	p := true
	root := "root"
	repo := &librarytest.Memory{Library: &domain.Library{Notebooks: []domain.Notebook{{ID: "root", Name: "Root"}, {ID: "child", Name: "Child", ParentID: &root}}, Notes: []domain.Note{{ID: "n1", NotebookID: &root, Title: "One", Body: "before", Tags: []string{}, Status: "Active", UpdatedAt: 1, Pinned: &p, CreatedAt: &n, Revisions: []domain.Revision{{Title: "Older", Body: "old", UpdatedAt: 0, SavedAt: 0}}}, {ID: "n2", NotebookID: &root, Title: "Two", Body: "body", Tags: []string{}, Status: "Active", UpdatedAt: 2}}, Templates: []domain.Template{{ID: "t1", Title: "Template", Body: "body"}}}}
	svc := librarytest.New(repo)
	svc.WithClock(func() time.Time { return time.UnixMilli(42) })
	return svc, repo
}

func TestNoteMutationsAndRevisionRestore(t *testing.T) {
	s, repo := fixture()
	if err := s.UpdateNote("n1", "Edited", "after"); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateNoteBody("n1", "after"); err != nil {
		t.Fatal(err)
	}
	n := repo.Library.Notes[0]
	if n.Title != "Edited" || len(n.Revisions) != 2 || n.Revisions[0].Body != "before" {
		t.Fatalf("update/revision = %+v", n)
	}
	if err := s.RestoreRevision("n1", 1); err != nil {
		t.Fatal(err)
	}
	if repo.Library.Notes[0].Body != "old" {
		t.Fatal("revision not restored")
	}
	if current := repo.Library.Notes[0].Revisions[0]; current.Title != "Edited" || current.Body != "after" {
		t.Fatalf("previous version was not saved: %+v", current)
	}
	if err := s.RestoreRevision("n1", 0); err != nil {
		t.Fatal(err)
	}
	if restored := repo.Library.Notes[0]; restored.Title != "Edited" || restored.Body != "after" {
		t.Fatalf("previous version was not restored: %+v", restored)
	}
	if err := s.SetStatus("n1", "Dropped"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetStatus("n1", "bad"); err == nil {
		t.Fatal("invalid status accepted")
	}
	if err := s.SetPinned("n1", false); err != nil || repo.Library.Notes[0].Pinned != nil {
		t.Fatal("unpin failed")
	}
	if err := s.TrashNote("n1"); err != nil || repo.Library.Notes[0].DeletedAt == nil {
		t.Fatal("trash failed")
	}
	if err := s.RestoreNote("n1"); err != nil || repo.Library.Notes[0].DeletedAt != nil {
		t.Fatal("restore failed")
	}
	if err := s.DeleteNote("n2"); err != nil || len(repo.Library.Notes) != 1 {
		t.Fatal("delete failed")
	}
}

func TestTagsDuplicateAndCreateFromTemplate(t *testing.T) {
	s, repo := fixture()
	if err := s.SetNoteTags("n1", []string{"one", "one", "two"}); err != nil {
		t.Fatal(err)
	}
	if len(repo.Library.Notes[0].Tags) != 2 {
		t.Fatalf("tags=%v", repo.Library.Notes[0].Tags)
	}
	copy, err := s.DuplicateNote("n1")
	if err != nil {
		t.Fatal(err)
	}
	if copy.Title != "One (copy)" || copy.Body != "before" || copy.ID == "n1" || copy.Pinned != nil || copy.SourceTemplateID != nil {
		t.Fatalf("duplicate=%+v", copy)
	}
	created, err := s.CreateNoteFromTemplate("t1", nil, []string{"tag"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if created.SourceTemplateID == nil || *created.SourceTemplateID != "t1" || created.Status != "Active" {
		t.Fatalf("template note=%+v", created)
	}
	if _, err := s.CreateNoteFromTemplate("missing", nil, nil, ""); err == nil {
		t.Fatal("missing template accepted")
	}
}

func TestBuiltInTemplatesAndApplication(t *testing.T) {
	s, repo := fixture()
	templates, err := s.ListTemplates()
	if err != nil || len(templates) != 37 {
		t.Fatalf("templates=%d err=%v", len(templates), err)
	}
	s.WithClock(func() time.Time { return time.Date(2024, 3, 9, 14, 5, 7, 0, time.UTC) })
	note, err := s.CreateNoteFromTemplate("note:template:daily-report", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if note.Title != "2024-03-09 - Daily Report" || note.SourceTemplateID == nil || *note.SourceTemplateID != "note:template:daily-report" {
		t.Fatalf("note=%+v", note)
	}
	if len(repo.Library.Notes) == 0 {
		t.Fatal("note was not persisted")
	}
	session, err := s.CreateNoteFromTemplate("note:template:agent-session", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	var template domain.Template
	for _, candidate := range templates {
		if candidate.ID == "note:template:agent-session" {
			template = candidate
			break
		}
	}
	body, instructions := template.SplitAgentInstructions()
	if instructions == "" || session.Body != body {
		t.Fatalf("session body=%q instructions=%q", session.Body, instructions)
	}
}

func TestMoveNotebookRejectsOwnSubtree(t *testing.T) {
	s, repo := fixture()
	grand := "grand"
	if err := s.AddNotebook(domain.Notebook{ID: grand, Name: "Grand", ParentID: strPtr("child")}); err != nil {
		t.Fatal(err)
	}
	if err := s.MoveNotebook("root", &grand); err == nil {
		t.Fatal("moved notebook into its descendant")
	}
	if err := s.MoveNotebook("child", strPtr("child")); err == nil {
		t.Fatal("moved notebook into itself")
	}
	if err := s.MoveNotebook("child", nil); err != nil {
		t.Fatal(err)
	}
	if repo.Library.Notebooks[1].ParentID != nil {
		t.Fatal("notebook was not moved to root")
	}
}
func strPtr(s string) *string { return &s }

func TestNotebookTreeAndTemplateMutations(t *testing.T) {
	s, repo := fixture()
	root := "root"
	if err := s.AddNotebook(domain.Notebook{ID: "grandchild", Name: "Grand", ParentID: &root}); err != nil {
		t.Fatal(err)
	}
	if err := s.RenameNotebook("root", "Renamed"); err != nil || repo.Library.Notebooks[0].Name != "Renamed" {
		t.Fatal("rename failed")
	}
	if err := s.SaveTemplate(domain.Template{ID: "t1", Title: "Changed", Body: "new"}); err != nil || repo.Library.Templates[0].Title != "Changed" {
		t.Fatal("template update failed")
	}
	if err := s.SaveTemplate(domain.Template{ID: "t2", Title: "Second", Body: "body"}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteTemplate("t1"); err != nil || len(repo.Library.Templates) != 1 {
		t.Fatal("template deletion failed")
	}
	if err := s.DeleteNotebook("root"); err != nil {
		t.Fatal(err)
	}
	if len(repo.Library.Notebooks) != 0 || repo.Library.Notes[0].NotebookID != nil || repo.Library.Notes[0].DeletedAt == nil {
		t.Fatal("notebook subtree deletion failed")
	}
}

func TestCreateMoveAndValidation(t *testing.T) {
	s, repo := fixture()
	if err := s.CreateNote(domain.Note{ID: "new", Title: "New", Body: "body", Tags: []string{}, Status: "Active"}); err != nil {
		t.Fatal(err)
	}
	created := repo.Library.Notes[len(repo.Library.Notes)-1]
	if created.CreatedAt == nil || created.UpdatedAt != 42 {
		t.Fatalf("creation timestamps = %+v", created)
	}
	if err := s.CreateNote(created); err == nil {
		t.Fatal("duplicate note accepted")
	}
	if err := s.MoveNote("new", ptr("child")); err != nil || *repo.Library.Notes[len(repo.Library.Notes)-1].NotebookID != "child" {
		t.Fatal("move failed")
	}
	if err := s.MoveNote("new", nil); err != nil || repo.Library.Notes[len(repo.Library.Notes)-1].NotebookID != nil {
		t.Fatal("unfile failed")
	}
	if err := s.MoveNote("new", ptr("missing")); err == nil {
		t.Fatal("missing notebook accepted")
	}
}

func TestErrorsAndSaveFailure(t *testing.T) {
	s, repo := fixture()
	if err := s.UpdateNote("missing", "", " "); err == nil {
		t.Fatal("missing note accepted")
	}
	if err := s.RestoreRevision("n1", 50); err == nil {
		t.Fatal("missing revision accepted")
	}
	if err := s.AddNotebook(domain.Notebook{ID: "bad", Name: "Bad", ParentID: ptr("missing")}); err == nil {
		t.Fatal("missing parent accepted")
	}
	if err := s.DeleteNotebook("missing"); err == nil {
		t.Fatal("missing notebook accepted")
	}
	if err := s.DeleteTemplate("missing"); err == nil {
		t.Fatal("missing template accepted")
	}
	repo.FailSave = true
	if err := s.TrashNote("n1"); err == nil {
		t.Fatal("save failure hidden")
	}
}
func ptr(v string) *string { return &v }

func TestMarkAgentUnreadLightweightAndTemplateInstructions(t *testing.T) {
	s, repo := fixture()
	originalUpdated := repo.Library.Notes[0].UpdatedAt
	originalRevisions := len(repo.Library.Notes[0].Revisions)
	if err := s.MarkAgentUnread("n1", true); err != nil {
		t.Fatal(err)
	}
	n := repo.Library.Notes[0]
	if n.AgentUnread == nil || !*n.AgentUnread || n.UpdatedAt != originalUpdated || len(n.Revisions) != originalRevisions {
		t.Fatalf("mark = %+v", n)
	}
	if err := s.MarkAgentUnread("n1", false); err != nil || repo.Library.Notes[0].AgentUnread != nil {
		t.Fatalf("clear = %+v err=%v", repo.Library.Notes[0], err)
	}
	if err := s.SaveTemplate(domain.Template{ID: "t2", Title: "Agent", Body: "<!-- agent -->Use dotnote links<!-- /agent -->\n\nBody"}); err != nil {
		t.Fatal(err)
	}
	all, err := s.ListTemplates()
	if err != nil {
		t.Fatal(err)
	}
	for _, tmpl := range all {
		if tmpl.ID == "t2" {
			if tmpl.Body != "Body" || tmpl.AgentInstructions != "Use dotnote links" {
				t.Fatalf("template = %+v", tmpl)
			}
		}
	}
	note, err := s.CreateNoteFromTemplate("t2", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if note.Body != "Body" {
		t.Fatalf("note body = %q", note.Body)
	}
}

func TestBulkUpdateSingleSaveAndUndo(t *testing.T) {
	root := "root"
	repo := &librarytest.Memory{Library: &domain.Library{
		Notebooks: []domain.Notebook{{ID: root, Name: "Root"}, {ID: "other", Name: "Other"}},
		Notes: []domain.Note{
			{ID: "n1", NotebookID: &root, Title: "One", Body: "b", Tags: []string{"keep"}, Status: "Active", UpdatedAt: 1},
			{ID: "n2", NotebookID: &root, Title: "Two", Body: "b", Tags: []string{}, Status: "Active", UpdatedAt: 1},
			{ID: "n3", NotebookID: &root, Title: "Three", Body: "b", Tags: []string{}, Status: "Active", UpdatedAt: 1},
		},
	}}
	svc := librarytest.New(repo)
	undo, err := svc.BulkUpdate([]string{"n1", "n2"}, library.BulkOperation{Kind: "addTag", Tag: "release"})
	if err != nil || repo.Saves != 1 {
		t.Fatalf("bulk addTag saves=%d err=%v", repo.Saves, err)
	}
	for _, id := range []string{"n1", "n2"} {
		found := false
		for _, n := range repo.Library.Notes {
			if n.ID == id {
				for _, tag := range n.Tags {
					if tag == "release" {
						found = true
					}
				}
			}
		}
		if !found {
			t.Fatalf("tag missing on %s", id)
		}
	}
	if len(undo.Notes) != 2 {
		t.Fatalf("undo notes = %d", len(undo.Notes))
	}
	trashUndo, err := svc.BulkUpdate([]string{"n1", "n2"}, library.BulkOperation{Kind: "trash"})
	if err != nil || repo.Saves != 2 {
		t.Fatalf("bulk trash saves=%d err=%v", repo.Saves, err)
	}
	for _, n := range repo.Library.Notes {
		if (n.ID == "n1" || n.ID == "n2") && n.DeletedAt == nil {
			t.Fatalf("%s not trashed", n.ID)
		}
	}
	if err := svc.BulkRestore(trashUndo); err != nil || repo.Saves != 3 {
		t.Fatalf("bulk restore saves=%d err=%v", repo.Saves, err)
	}
	for _, n := range repo.Library.Notes {
		if (n.ID == "n1" || n.ID == "n2") && n.DeletedAt != nil {
			t.Fatalf("%s not restored", n.ID)
		}
	}
	if _, err := svc.BulkUpdate([]string{"n1"}, library.BulkOperation{Kind: "move", NotebookID: ptr("missing")}); err == nil {
		t.Fatal("missing notebook accepted")
	}
}

func TestNotebookIconOrderAndTemplates(t *testing.T) {
	s, repo := fixture()
	icon := "📚"
	if err := s.SetNotebookIcon("root", &icon); err != nil || repo.Library.Notebooks[0].Icon == nil || *repo.Library.Notebooks[0].Icon != icon {
		t.Fatalf("icon update failed: %+v err=%v", repo.Library.Notebooks[0], err)
	}
	if err := s.SetNotebookIcon("root", ptr("")); err != nil || repo.Library.Notebooks[0].Icon != nil {
		t.Fatal("empty icon did not clear")
	}
	if _, err := s.ReorderNotebook("root", ptr("child"), nil, nil); err == nil {
		t.Fatal("reparent into descendant accepted")
	}
	if _, err := s.ReorderNotebook("child", nil, nil, nil); err != nil {
		t.Fatalf("reparent failed: %v", err)
	}
	order, err := s.ReorderNotebook("root", nil, ptr("child"), nil)
	childOrder := 0.0
	for _, b := range repo.Library.Notebooks {
		if b.ID == "child" && b.Order != nil {
			childOrder = *b.Order
		}
	}
	if err != nil || order >= childOrder {
		t.Fatalf("order=%v childOrder=%v err=%v", order, childOrder, err)
	}
	root := repo.Library.Notebooks[0]
	if root.Order == nil || *root.Order != order {
		t.Fatalf("order not persisted: %+v", root)
	}
	templatesOut, listErr := s.Usecases.ListNotebookTemplates.Execute(context.Background(), library.ListNotebookTemplatesInput{})
	if listErr != nil || len(templatesOut.Data) != 5 {
		t.Fatalf("notebook templates = %d err=%v", len(templatesOut.Data), listErr)
	}
	book, err := s.CreateNotebookFromTemplate("notebook:knowledge-base")
	if err != nil || book.Name != "Knowledge base" || book.Icon == nil {
		t.Fatalf("created template book = %+v err=%v", book, err)
	}
	children := 0
	notes := 0
	for _, b := range repo.Library.Notebooks {
		if b.ParentID != nil && *b.ParentID == book.ID {
			children++
		}
	}
	for _, n := range repo.Library.Notes {
		if n.NotebookID != nil && (*n.NotebookID == book.ID || repo.Library.Notebooks[len(repo.Library.Notebooks)-1].ID == *n.NotebookID || n.SourceTemplateID == nil && n.Title != "One" && n.Title != "Two") {
			notes++
		}
	}
	if children != 3 || len(repo.Library.Notes) < 5 {
		t.Fatalf("children=%d notes=%d total=%d", children, notes, len(repo.Library.Notes))
	}
}

func TestActivitySeedRecordingDedupeTrimmingAndTrash(t *testing.T) {
	now := time.Date(2026, 5, 14, 10, 0, 0, 0, time.Local)
	created := float64(time.Date(2026, 4, 10, 9, 0, 0, 0, time.Local).UnixMilli())
	revTime := float64(time.Date(2026, 4, 10, 12, 0, 0, 0, time.Local).UnixMilli())
	old := float64(time.Date(2025, 1, 1, 9, 0, 0, 0, time.Local).UnixMilli())
	repo := &librarytest.Memory{Library: &domain.Library{
		Notebooks: []domain.Notebook{{ID: "b", Name: "B"}},
		Notes: []domain.Note{
			{ID: "n", NotebookID: ptr("b"), Title: "T", Body: "b", Tags: []string{}, Status: "Active", CreatedAt: &created, UpdatedAt: revTime, Revisions: []domain.Revision{{Title: "T", Body: "old", UpdatedAt: revTime, SavedAt: revTime}}},
			{ID: "old", NotebookID: ptr("b"), Title: "Old", Body: "b", Tags: []string{}, Status: "Active", CreatedAt: &old, UpdatedAt: old},
		},
	}}
	svc := librarytest.New(repo)
	svc.WithClock(func() time.Time { return now })
	lib, err := svc.LoadLibrary()
	if err != nil {
		t.Fatal(err)
	}
	day := "2026-04-10"
	if lib.Activity[day].Created != 1 || lib.Activity[day].Edited != 1 {
		t.Fatalf("seeded activity = %+v", lib.Activity)
	}
	if _, exists := lib.Activity["2025-01-01"]; exists {
		t.Fatalf("old activity was not trimmed: %+v", lib.Activity)
	}
	if err := svc.UpdateNoteBody("n", "changed"); err != nil {
		t.Fatal(err)
	}
	if err := svc.UpdateNoteBody("n", "changed again"); err != nil {
		t.Fatal(err)
	}
	today := "2026-05-14"
	if repo.Library.Activity[today].Edited != 1 {
		t.Fatalf("same note edited count = %+v", repo.Library.Activity[today])
	}
	if err := svc.TrashNote("n"); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteNote("n"); err != nil {
		t.Fatal(err)
	}
	if repo.Library.Activity[day].Created != 1 || repo.Library.Activity[day].Edited != 1 {
		t.Fatalf("activity lost after trash deletion: %+v", repo.Library.Activity)
	}
	n := domain.Note{ID: "n2", NotebookID: ptr("b"), Title: "N2", Body: "b", Tags: []string{}, Status: "Active"}
	if err := svc.CreateNote(n); err != nil {
		t.Fatal(err)
	}
	if repo.Library.Activity[today].Created != 1 {
		t.Fatalf("created count = %+v", repo.Library.Activity[today])
	}
}

func TestActivityDedupePersistsAcrossRestartSameDayAndResetsNextDay(t *testing.T) {
	day1 := time.Date(2026, 5, 14, 10, 0, 0, 0, time.Local)
	repo := &librarytest.Memory{Library: &domain.Library{
		Notebooks: []domain.Notebook{{ID: "b", Name: "B"}},
		Notes:     []domain.Note{{ID: "n", NotebookID: ptr("b"), Title: "N", Body: "v0", Tags: []string{}, Status: "Active", UpdatedAt: 1}},
	}}
	svc := librarytest.New(repo)
	svc.WithClock(func() time.Time { return day1 })
	if err := svc.UpdateNoteBody("n", "v1"); err != nil {
		t.Fatal(err)
	}
	if repo.Library.Activity["2026-05-14"].Edited != 1 || repo.Library.ActivityDay != "2026-05-14" || len(repo.Library.ActivityIDs) != 1 || repo.Library.ActivityIDs[0] != "n" {
		t.Fatalf("first edit activity = %+v day=%q ids=%v", repo.Library.Activity, repo.Library.ActivityDay, repo.Library.ActivityIDs)
	}
	svc2 := librarytest.New(repo)
	svc2.WithClock(func() time.Time { return day1.Add(2 * time.Hour) })
	if err := svc2.UpdateNoteBody("n", "v2"); err != nil {
		t.Fatal(err)
	}
	if repo.Library.Activity["2026-05-14"].Edited != 1 {
		t.Fatalf("restart same day double counted: %+v", repo.Library.Activity)
	}
	if len(repo.Library.ActivityIDs) != 1 {
		t.Fatalf("activity ids grew: %v", repo.Library.ActivityIDs)
	}
	repo.Library.Notes = append(repo.Library.Notes, domain.Note{ID: "n2", NotebookID: ptr("b"), Title: "N2", Body: "q", Tags: []string{}, Status: "Active", UpdatedAt: 1})
	svc3 := librarytest.New(repo)
	svc3.WithClock(func() time.Time { return day1.Add(3 * time.Hour) })
	if err := svc3.UpdateNoteBody("n2", "q2"); err != nil {
		t.Fatal(err)
	}
	if repo.Library.Activity["2026-05-14"].Edited != 2 || len(repo.Library.ActivityIDs) != 2 {
		t.Fatalf("second note activity = %+v ids=%v", repo.Library.Activity, repo.Library.ActivityIDs)
	}
	day2 := day1.AddDate(0, 0, 1)
	svc4 := librarytest.New(repo)
	svc4.WithClock(func() time.Time { return day2 })
	if err := svc4.UpdateNoteBody("n", "v3"); err != nil {
		t.Fatal(err)
	}
	if repo.Library.ActivityDay != "2026-05-15" || len(repo.Library.ActivityIDs) != 1 || repo.Library.ActivityIDs[0] != "n" {
		t.Fatalf("next day ids = %q %v", repo.Library.ActivityDay, repo.Library.ActivityIDs)
	}
	if repo.Library.Activity["2026-05-15"].Edited != 1 {
		t.Fatalf("next day activity = %+v", repo.Library.Activity)
	}
}
