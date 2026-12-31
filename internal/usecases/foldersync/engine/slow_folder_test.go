package engine_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	foldersyncstore "dotnote/internal/adapters/datasources/foldersync"
	"dotnote/internal/adapters/datasources/markdownio"
	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"dotnote/internal/usecases/foldersync/engine"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const slowFolderLimit = 5 * time.Second

type slowFiles struct {
	engine.Files
	entered chan struct{}
	release chan struct{}
}

func (f slowFiles) WriteNote(folder, path, body string) error {
	close(f.entered)
	<-f.release
	return f.Files.WriteNote(folder, path, body)
}

func waitFor(t *testing.T, done <-chan error, message string) {
	t.Helper()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(slowFolderLimit):
		t.Fatal(message)
	}
}

func openLinkedLibrary(t *testing.T, profile string) libraryrepo.Repository {
	t.Helper()
	ctx, root := context.Background(), "root"
	repo, err := libraryrepo.OpenRepository(ctx, profile, filepath.Join(profile, "notes.json"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = repo.Close() })
	require.NoError(t, repo.Initialize(ctx, &domain.Library{
		Notebooks: []domain.Notebook{{ID: root, Name: "Notes"}},
		Notes: []domain.Note{
			{ID: "linked", NotebookID: &root, Title: "Linked", Body: "exported", Tags: []string{}, Status: domain.NoteStatusActive, UpdatedAt: 1},
			{ID: "unrelated", Title: "Unrelated", Tags: []string{}, Status: domain.NoteStatusActive, UpdatedAt: 1},
		},
	}))
	return repo
}

func TestSlowLinkedFolderDoesNotBlockReadsOrLoseEdits(t *testing.T) {
	ctx := context.Background()
	profile, folder := t.TempDir(), t.TempDir()
	repo := openLinkedLibrary(t, profile)
	require.NoError(t, os.WriteFile(filepath.Join(folder, "Imported.md"), []byte("imported"), 0o600))
	files := slowFiles{Files: foldersyncstore.New(profile), entered: make(chan struct{}), release: make(chan struct{})}
	service := engine.New(repo, markdownio.NewScanner(), files, fakeBranchReader{})
	released := false
	release := func() {
		if !released {
			released = true
			close(files.release)
		}
	}
	t.Cleanup(release)
	synced := make(chan error, 1)
	go func() {
		_, err := service.Enable(folder, "root", nil)
		synced <- err
	}()
	select {
	case <-files.entered:
	case <-time.After(slowFolderLimit):
		t.Fatal("the folder was not written")
	}

	read := make(chan error, 1)
	go func() {
		if _, err := repo.GetNote(ctx, libraryrepo.GetNoteFilterOptions{ID: "unrelated"}); err != nil {
			read <- err
			return
		}
		_, err := repo.ListNotes(ctx, libraryrepo.ListNotesFilterOptions{})
		read <- err
	}()
	waitFor(t, read, "reading notes waited for the linked folder")
	edited := make(chan error, 1)
	go func() {
		edited <- repo.UpdateNoteText(ctx, "unrelated", time.Now(), func(note *domain.Note) error {
			note.Body = "edited meanwhile"
			return nil
		})
	}()
	time.Sleep(50 * time.Millisecond)
	release()
	waitFor(t, synced, "the sync did not finish")
	waitFor(t, edited, "the edit did not finish")

	lib, err := repo.GetLibrary(ctx)
	require.NoError(t, err)
	assert.Equal(t, "edited meanwhile", lib.NoteByID("unrelated").Body)
	assert.Len(t, lib.Notes, 3)
	exported, err := os.ReadFile(filepath.Join(folder, "Linked.md"))
	require.NoError(t, err)
	assert.Equal(t, "exported", string(exported))
}
