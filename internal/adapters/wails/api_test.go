package wailsadapter

import (
	"context"
	"dotnote/internal/usecases/backups"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/adapters/datasources/profilefiles"
	"dotnote/internal/domain"
	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/platform/config"
)

func TestLibraryAPIUsesValidatedAtomicStore(t *testing.T) {
	profile := t.TempDir()
	fixture, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "library", "full.json"))
	if err != nil {
		t.Fatal(err)
	}
	fixture = []byte(strings.ReplaceAll(string(fixture), "dotnote-asset:", "https://example.invalid/"))
	if err := os.WriteFile(filepath.Join(profile, "notes.json"), fixture, 0o600); err != nil {
		t.Fatal(err)
	}
	api := NewLibraryAPI(testContext(t, profile).Usecases.Library)
	library, err := loadLibrary(api)
	if err != nil {
		t.Fatal(err)
	}
	updated, err := noteData(api.UpdateNote(UpdateNoteRequest{NoteID: library.Notes[0].ID, Title: "Changed", Body: library.Notes[0].Body}))
	if err != nil || updated.UpdatedAt == 0 {
		t.Fatal(err)
	}
	updated, err = noteData(api.SetNoteTags(SetNoteTagsRequest{NoteID: library.Notes[0].ID, Tags: []string{"api", "api"}}))
	if err != nil || len(updated.Tags) != 1 {
		t.Fatal(err)
	}
	copy, err := noteData(api.DuplicateNote(DuplicateNoteRequest{NoteID: library.Notes[0].ID}))
	if err != nil || copy.Title != "Changed (copy)" {
		t.Fatalf("duplicate=%+v err=%v", copy, err)
	}
	created, err := noteData(api.CreateNoteFromTemplate(CreateNoteFromTemplateRequest{TemplateID: library.Templates[0].ID, Tags: []string{}}))
	if err != nil || created.SourceTemplateID == nil || *created.SourceTemplateID != library.Templates[0].ID {
		t.Fatalf("template note=%+v err=%v", created, err)
	}
	trashed, err := noteData(api.TrashNote(TrashNoteRequest{NoteID: library.Notes[0].ID}))
	if err != nil || trashed.DeletedAt == nil {
		t.Fatal(err)
	}
	restored, err := noteData(api.RestoreNote(RestoreNoteRequest{NoteID: library.Notes[0].ID}))
	if err != nil || restored.DeletedAt != nil {
		t.Fatal(err)
	}
	written, err := os.ReadFile(filepath.Join(profile, "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != string(fixture) {
		t.Fatal("canonical writes modified the source notes.json")
	}
	if _, err := os.Stat(filepath.Join(profile, "library.sqlite")); err != nil {
		t.Fatal("canonical library.sqlite missing")
	}
	ctx2 := testContext(t, profile)
	reloaded, err := testLibrary(ctx2).LoadLibrary()
	if err != nil {
		t.Fatal(err)
	}
	var note *domain.Note
	for i := range reloaded.Notes {
		if reloaded.Notes[i].ID == library.Notes[0].ID {
			note = &reloaded.Notes[i]
		}
	}
	if note == nil || note.Title != "Changed" || note.DeletedAt != nil || len(note.Tags) != 1 {
		t.Fatalf("canonical reload note=%+v", note)
	}
	duplicateFound := false
	for _, n := range reloaded.Notes {
		if n.Title == "Changed (copy)" {
			duplicateFound = true
		}
	}
	if !duplicateFound {
		t.Fatal("duplicate note missing after reload")
	}
	backupPath := filepath.Join(t.TempDir(), "backup.sqlite")
	if _, err := ctx2.Usecases.Backups.CreateBackup.Execute(context.Background(), backups.CreateBackupInput{Path: backupPath, Replace: true}); err != nil {
		t.Fatal(err)
	}
	backupLib, err := readBackup(ctx2, backupPath)
	if err != nil || len(backupLib.Notes) == 0 {
		t.Fatalf("backup snapshot unreadable: %v", err)
	}
	var backupNote *domain.Note
	for i := range backupLib.Notes {
		if backupLib.Notes[i].ID == library.Notes[0].ID {
			backupNote = &backupLib.Notes[i]
		}
	}
	if backupNote == nil || backupNote.Title != "Changed" || backupNote.DeletedAt != nil {
		t.Fatalf("backup snapshot note=%+v", backupNote)
	}
	if _, err := api.SetNoteStatus(SetNoteStatusRequest{NoteID: library.Notes[0].ID, Status: "invalid"}); err == nil {
		t.Fatal("invalid status accepted")
	}
	results, err := api.SearchNotes(SearchNotesRequest{})
	if err != nil || len(results.Data) == 0 {
		t.Fatalf("search failed: %v", err)
	}
}
func testContext(t *testing.T, profile string) *bootstrap.Context {
	t.Helper()
	app := bootstrap.New(config.Profile{Dir: profile})
	t.Cleanup(func() { _ = app.Close() })
	return app
}

func TestLibraryIOAPIImportsAndExportsMarkdown(t *testing.T) {
	profile := t.TempDir()
	fixture, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "library", "sample.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profile, "notes.json"), fixture, 0o600); err != nil {
		t.Fatal(err)
	}
	ctx := testContext(t, profile)
	api := NewLibraryIOAPI(ctx.Usecases.LibraryIO)
	source := filepath.Join(profile, "Product spec.md")
	if err := os.WriteFile(source, []byte("# Requirements\\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	library, err := testLibrary(ctx).LoadLibrary()
	if err != nil {
		t.Fatal(err)
	}
	notebook := library.Notebooks[0].ID
	imported, err := api.ImportMarkdownFile(ImportMarkdownFileRequest{Path: source, NotebookID: &notebook})
	if err != nil {
		t.Fatal(err)
	}
	exported, err := api.ExportMarkdownFile(ExportMarkdownFileRequest{Path: filepath.Join(profile, "out.md"), NoteID: imported.Data})
	if err != nil || exported.Data.Count != 1 {
		t.Fatalf("export=%+v err=%v", exported, err)
	}
	if _, err := os.Stat(exported.Data.File); err != nil {
		t.Fatal(err)
	}
}

func TestAttachmentAPIAddsBytesAndReadsPickedFile(t *testing.T) {
	profile := t.TempDir()
	api := NewAttachmentAPI(testContext(t, profile).Usecases.Attachments)
	ref, err := api.AddAttachment(AddAttachmentRequest{Name: "a.txt", Data: []byte("attachment data")})
	if err != nil || !strings.Contains(ref.Data, "dotnote-asset:") {
		t.Fatalf("reference=%+v err=%v", ref, err)
	}
	file := filepath.Join(profile, "source.txt")
	if err := os.WriteFile(file, []byte("from picker"), 0o600); err != nil {
		t.Fatal(err)
	}
	picked, err := api.AttachFile(AttachFileRequest{Path: file})
	if err != nil || !strings.Contains(picked.Data, "[source.txt]") {
		t.Fatalf("picked=%+v err=%v", picked, err)
	}
}

func TestMarkdownAPIUsesGoldmarkAdapter(t *testing.T) {
	api := NewMarkdownAPI(testContext(t, t.TempDir()).Usecases.Markdown)
	if got := render(api, "# Test"); !strings.Contains(got, "<h1") || !strings.Contains(got, "Test") {
		t.Fatalf("rendered markdown = %q", got)
	}
	outline, err := api.Outline(OutlineMarkdownRequest{Source: "# Test"})
	if err != nil || len(outline.Data) != 1 || outline.Data[0].Text != "Test" {
		t.Fatalf("outline = %+v", outline)
	}
}

func TestSettingsAndUIStateAPIs(t *testing.T) {
	profile := t.TempDir()
	settings := NewSettingsAPI(testContext(t, profile).Usecases.Profile)
	state, err := settings.GetWorkspaceSettings()
	if err != nil || state.Data.FontSize != 13 {
		t.Fatalf("default settings: %+v %v", state, err)
	}
	if _, err := settings.UpdateWorkspaceSettings(UpdateWorkspaceSettingsRequest{Patch: map[string]any{"fontFamily": "bad,"}}); err == nil {
		t.Fatal("invalid preferences accepted")
	}
	updatedOutput, err := settings.UpdateWorkspaceSettings(UpdateWorkspaceSettingsRequest{Patch: map[string]any{"fontSize": 18, "wrap": false}})
	if err != nil || updatedOutput.Data.FontSize != 18 || updatedOutput.Data.Wrap {
		t.Fatalf("updated settings %+v %v", updatedOutput, err)
	}
	if _, err := os.Stat(filepath.Join(profile, "workspace-settings.json")); err != nil {
		t.Fatalf("preferences were not stored separately: %v", err)
	}
	if _, err := os.Stat(filepath.Join(profile, "notes.json")); !os.IsNotExist(err) {
		t.Fatal("fresh canonical profile should not have notes.json")
	}
	hidden := true
	if _, err := settings.UpdateOnboarding(UpdateOnboardingRequest{Hidden: &hidden, Complete: "note"}); err != nil {
		t.Fatal(err)
	}
	onboarding, err := settings.GetOnboarding()
	if err != nil || !onboarding.Data.Hidden || len(onboarding.Data.Completed) != 1 {
		t.Fatalf("onboarding %+v %v", onboarding, err)
	}
	ui := NewUIStateAPI(testContext(t, profile).Usecases.Profile)
	if err := ui.UpdateUIState(UpdateUIStateRequest{Patch: map[string]any{"view": "split", "width": 300}}); err != nil {
		t.Fatal(err)
	}
	loaded, err := ui.GetUIState()
	if err != nil || string(loaded.Data["view"]) != `"split"` {
		t.Fatalf("UI state %s %v", loaded, err)
	}
	var roundTrip domain.WorkspaceSettings
	raw, err := json.Marshal(updatedOutput.Data)
	if err != nil || profilefiles.UnmarshalWorkspaceSettings(raw, &roundTrip) != nil {
		t.Fatal("settings do not round-trip")
	}
}

func loadLibrary(api *LibraryAPI) (domain.Library, error) {
	output, err := api.LoadLibrary()
	if err != nil {
		return domain.Library{}, err
	}
	raw, err := json.Marshal(output.Data)
	if err != nil {
		return domain.Library{}, err
	}
	var decoded domain.Library
	return decoded, libraryformat.UnmarshalLibrary(raw, &decoded)
}

func noteData[T any](output *T, err error) (domain.Note, error) {
	if err != nil {
		return domain.Note{}, err
	}
	wrapped, err := decodeAs[struct{ Data json.RawMessage }](output)
	if err != nil {
		return domain.Note{}, err
	}
	var decoded domain.Note
	return decoded, libraryformat.UnmarshalNote(wrapped.Data, &decoded)
}

func decodeAs[T any](value any) (T, error) {
	var decoded T
	raw, err := json.Marshal(value)
	if err != nil {
		return decoded, err
	}
	return decoded, json.Unmarshal(raw, &decoded)
}

func readBackup(app *bootstrap.Context, path string) (domain.Library, error) {
	output, appErr := app.Usecases.Backups.ReadBackup.Execute(context.Background(), backups.ReadBackupInput{Path: path})
	if appErr != nil {
		return domain.Library{}, appErr
	}
	raw, err := json.Marshal(output.Data)
	if err != nil {
		return domain.Library{}, err
	}
	var decoded domain.Library
	return decoded, libraryformat.UnmarshalLibrary(raw, &decoded)
}
