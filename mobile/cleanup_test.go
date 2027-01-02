package mobile

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestOpeningCoreRunsCleanup(t *testing.T) {
	profile := t.TempDir()
	ctx := context.Background()
	repo, err := library.OpenRepository(ctx, profile, filepath.Join(profile, "notes.json"))
	require.NoError(t, err)
	require.NoError(t, repo.Initialize(ctx, templates.StarterLibrary()))
	now := time.Now().Truncate(time.Millisecond)
	old := now.Add(-60 * 24 * time.Hour)
	deleted := float64(old.UnixMilli())
	require.NoError(t, repo.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		note := lib.Notes[0].Clone()
		note.ID, note.DeletedAt = "expired-mobile-note", &deleted
		lib.Notes = append(lib.Notes, note)
		return true, nil
	}))
	files := attachments.New(profile)
	id, _, err := files.Add("test.txt", []byte("mobile cleanup"))
	require.NoError(t, err)
	path := filepath.Join(profile, "attachments", id)
	require.NoError(t, os.Chtimes(path, old, old))
	require.NoError(t, repo.Close())
	db, err := sql.Open("sqlite", filepath.Join(profile, "library.sqlite"))
	require.NoError(t, err)
	_, err = db.Exec(`INSERT OR REPLACE INTO meta(key,value) VALUES('trash_purge_from',?)`, fmt.Sprint(old.UnixMilli()))
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO attachment_orphans(id,unreferenced_since) VALUES(?,?)`, id, old.UnixMilli())
	require.NoError(t, err)
	require.NoError(t, db.Close())
	core, err := openWithClock(profile, "UTC", &memorySecrets{values: map[string]string{}}, &memoryEvents{}, func() time.Time { return now })
	require.NoError(t, err)
	defer core.Close()
	require.Eventually(t, func() bool {
		_, err := os.Stat(path)
		if !os.IsNotExist(err) {
			return false
		}
		query, err := sql.Open("sqlite", filepath.Join(profile, "library.sqlite"))
		if err != nil {
			return false
		}
		defer query.Close()
		var count int
		return query.QueryRow(`SELECT count(*) FROM notes WHERE id='expired-mobile-note'`).Scan(&count) == nil && count == 0
	}, 5*time.Second, 10*time.Millisecond)
	core.Resume()
}
