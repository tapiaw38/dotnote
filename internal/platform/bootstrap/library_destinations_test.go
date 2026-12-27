package bootstrap_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/platform/config"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/libraryfile"
	"dotnote/internal/usecases/attachments"
	"dotnote/internal/usecases/backups"
	"dotnote/internal/usecases/capture"
	"dotnote/internal/usecases/htmlexport"
	"dotnote/internal/usecases/libraryio"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type writeOver func(*testing.T, *bootstrap.Context, string) bool

var libraryWriters = map[string]writeOver{
	"a manual backup": func(_ *testing.T, app *bootstrap.Context, path string) bool {
		_, err := app.Usecases.Backups.CreateBackup.Execute(context.Background(), backups.CreateBackupInput{Path: path, Replace: true})
		return err == nil
	},
	"a Markdown export": func(t *testing.T, app *bootstrap.Context, path string) bool {
		note := saveNote(t, app, "exported")
		_, err := app.Usecases.LibraryIO.ExportMarkdownFile.Execute(context.Background(), libraryio.ExportMarkdownFileInput{Path: path, NoteID: note})
		return err == nil
	},
	"an HTML export": func(_ *testing.T, app *bootstrap.Context, path string) bool {
		_, err := app.Usecases.HTMLExport.ExportNoteHTML.Execute(context.Background(), htmlexport.ExportNoteHTMLInput{Path: path, Page: htmlexport.Page{ID: "page", Title: "Page", HTML: "<p>Page</p>"}})
		return err == nil
	},
	"a saved attachment": func(t *testing.T, app *bootstrap.Context, path string) bool {
		id, _, addErr := app.Repositories.Attachments.Add("notes.txt", []byte("attachment"))
		require.NoError(t, addErr)
		_, err := app.Usecases.Attachments.SaveAttachment.Execute(context.Background(), attachments.SaveAttachmentInput{URI: "dotnote-asset:" + id, Name: "notes.txt", ChoosePath: func(string) (string, error) { return path, nil }})
		return err == nil
	},
}

var libraryDestinations = map[string]func(*testing.T, string) string{
	"the database":        func(_ *testing.T, profile string) string { return libraryfile.Path(profile) },
	"the write-ahead log": func(_ *testing.T, profile string) string { return libraryfile.Path(profile) + "-wal" },
	"the shared memory":   func(_ *testing.T, profile string) string { return libraryfile.Path(profile) + "-shm" },
	"a hard link to the database": func(t *testing.T, profile string) string {
		alias := filepath.Join(t.TempDir(), "alias.sqlite")
		require.NoError(t, os.Link(libraryfile.Path(profile), alias))
		return alias
	},
}

func saveNote(t *testing.T, app *bootstrap.Context, title string) string {
	t.Helper()
	saved, err := app.Usecases.Capture.SaveQuickNote.Execute(context.Background(), capture.SaveQuickNoteInput{Title: title, Body: title})
	require.Nil(t, err)
	return saved.Data.Note.ID
}

func TestAutomaticBackupNeverWritesOverTheOpenLibrary(t *testing.T) {
	parent := t.TempDir()
	profile := config.Profile{Dir: filepath.Join(parent, "Dotnote Backup", "data")}
	require.NoError(t, os.MkdirAll(profile.Dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(parent, "Dotnote Backup", ".dotnote-backup.json"), []byte(`{"format":"dotnote-automatic-backup","version":1,"owner":"11111111-1111-1111-1111-111111111111"}`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(profile.Dir, "backup-settings.json"), []byte(`{"owner":"11111111-1111-1111-1111-111111111111","folder":""}`), 0o600))
	app := bootstrap.New(profile)
	defer func() { assert.NoError(t, app.Close()) }()

	_, err := app.Usecases.Backups.ApplyAutomaticBackup.Execute(context.Background(), backups.ApplyAutomaticBackupInput{Folder: parent})

	require.NotNil(t, err)
	assert.Equal(t, mappings.BackupLiveLibraryError.Message, err.Message())
}

func TestNothingIsWrittenOverTheOpenLibrary(t *testing.T) {
	for writer, write := range libraryWriters {
		for destination, choose := range libraryDestinations {
			t.Run(writer+" onto "+destination, func(t *testing.T) {
				profile := config.Profile{Dir: t.TempDir()}
				first := bootstrap.New(profile)
				before := saveNote(t, first, "before")
				require.NoError(t, first.Close())
				app := bootstrap.New(profile)

				accepted := write(t, app, choose(t, profile.Dir))

				assert.False(t, accepted, "the open library was accepted as a destination")
				after := saveNote(t, app, "after")
				_ = app.Close()
				reopened := bootstrap.New(profile)
				defer func() { assert.NoError(t, reopened.Close()) }()
				for when, id := range map[string]string{"before": before, "after": after} {
					note, err := reopened.Repositories.Library.GetNote(context.Background(), libraryrepo.GetNoteFilterOptions{ID: id})
					require.NoError(t, err, "the library cannot be read")
					assert.NotNil(t, note, "the note written %s was lost", when)
				}
			})
		}
	}
}
