package library_test

import (
	"context"
	"path/filepath"
	"testing"

	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSchemaTwoMigratesWithoutRewritingNoteJSON(t *testing.T) {
	profile := t.TempDir()
	notesPath := filepath.Join(profile, "notes.json")
	repo, err := openTest(profile, notesPath)
	require.NoError(t, err)
	require.NoError(t, repo.Initialize(templates.StarterLibrary()))
	before := noteJSON(t, repo)
	_, err = repo.DB.Exec(`DROP TRIGGER IF EXISTS notes_sync_insert`)
	require.NoError(t, err)
	_, err = repo.DB.Exec(`DROP TRIGGER IF EXISTS notes_sync_update`)
	require.NoError(t, err)
	_, err = repo.DB.Exec(`DROP TRIGGER IF EXISTS notes_sync_delete`)
	require.NoError(t, err)
	_, err = repo.DB.Exec(`DROP TRIGGER IF EXISTS notebooks_sync_insert`)
	require.NoError(t, err)
	_, err = repo.DB.Exec(`DROP TRIGGER IF EXISTS notebooks_sync_update`)
	require.NoError(t, err)
	_, err = repo.DB.Exec(`DROP TRIGGER IF EXISTS notebooks_sync_delete`)
	require.NoError(t, err)
	_, err = repo.DB.Exec(`DROP TRIGGER IF EXISTS templates_sync_insert`)
	require.NoError(t, err)
	_, err = repo.DB.Exec(`DROP TRIGGER IF EXISTS templates_sync_update`)
	require.NoError(t, err)
	_, err = repo.DB.Exec(`DROP TRIGGER IF EXISTS templates_sync_delete`)
	require.NoError(t, err)
	_, err = repo.DB.Exec(`DROP TABLE IF EXISTS sync_entities`)
	require.NoError(t, err)
	_, err = repo.DB.Exec(`DROP TABLE IF EXISTS sync_dirty`)
	require.NoError(t, err)
	_, err = repo.DB.Exec(`DELETE FROM meta WHERE key LIKE 'sync_%'`)
	require.NoError(t, err)
	_, err = repo.DB.Exec(`UPDATE meta SET value='2' WHERE key='schema_version'`)
	require.NoError(t, err)
	require.NoError(t, repo.Close())

	migrated, err := openTest(profile, notesPath)
	require.NoError(t, err)
	defer migrated.Close()
	assert.Equal(t, before, noteJSON(t, migrated))
	var version string
	require.NoError(t, migrated.DB.QueryRow(`SELECT value FROM meta WHERE key='schema_version'`).Scan(&version))
	assert.Equal(t, libraryrepo.SchemaVersion, version)
	var tables int
	require.NoError(t, migrated.DB.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name IN ('sync_entities','sync_dirty','sync_inflight')`).Scan(&tables))
	assert.Equal(t, 3, tables)
	notes, books, err := migrated.Repo.StarterIDs(context.Background())
	require.NoError(t, err)
	assert.Empty(t, notes)
	assert.Empty(t, books)
	require.NoError(t, migrated.Close())
	again, err := openTest(profile, notesPath)
	require.NoError(t, err)
	defer again.Close()
	assert.Equal(t, before, noteJSON(t, again))
}

func TestInitializeStoresStarterIDs(t *testing.T) {
	repository := openRepository(t)
	lib, err := repository.GetLibrary(context.Background())
	require.NoError(t, err)
	notes, books, err := repository.StarterIDs(context.Background())
	require.NoError(t, err)
	assert.Len(t, notes, len(lib.Notes))
	assert.Len(t, books, len(lib.Notebooks))
	assert.Equal(t, lib.Notes[0].ID, notes[0])
	assert.Equal(t, lib.Notebooks[0].ID, books[0])
}

func noteJSON(t *testing.T, repo *testRepo) map[string]string {
	t.Helper()
	rows, err := repo.DB.Query(`SELECT id, note_json FROM notes ORDER BY id`)
	require.NoError(t, err)
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var id, raw string
		require.NoError(t, rows.Scan(&id, &raw))
		out[id] = raw
	}
	require.NoError(t, rows.Err())
	return out
}

func pendingByID(t *testing.T, repository libraryrepo.Repository, kind, id string) domain.SyncPending {
	t.Helper()
	pending, err := repository.ListSyncPending(context.Background())
	require.NoError(t, err)
	for _, item := range pending {
		if item.Kind == kind && item.ID == id {
			return item
		}
	}
	t.Fatalf("missing pending %s %s", kind, id)
	return domain.SyncPending{}
}
