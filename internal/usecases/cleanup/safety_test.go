package cleanup_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/domain"
	"dotnote/internal/usecases/cleanup"
	"dotnote/internal/usecases/library/librarytest"
	"github.com/stretchr/testify/require"
)

func TestAliasKeepsStoredAttachment(t *testing.T) {
	ctx := context.Background()
	profile := t.TempDir()
	repo := librarytest.OpenSQLite(t, profile, filepath.Join(profile, "notes.json"))
	files := attachments.New(profile)
	stored, _, err := files.Add("file.txt", []byte("alias target"))
	require.NoError(t, err)
	source, _, err := files.Add("file.txt", []byte("source"))
	require.NoError(t, err)
	db, err := sql.Open("sqlite", repo.DBPath())
	require.NoError(t, err)
	defer db.Close()
	_, err = db.Exec(`INSERT INTO attachment_aliases(source_id,stored_id) VALUES(?,?)`, source, stored)
	require.NoError(t, err)
	require.NoError(t, repo.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		lib.Notes[0].Body = fmt.Sprintf("![x](dotnote-asset:%s)", source)
		return true, nil
	}))
	now := time.Now().Add(time.Hour)
	for _, id := range []string{source, stored} {
		require.NoError(t, os.Chtimes(filepath.Join(profile, "attachments", id), now.Add(-90*24*time.Hour), now.Add(-90*24*time.Hour)))
	}
	service := cleanup.New(repo, files, backupLock{}, nil, func() time.Time { return now })
	require.NoError(t, service.CleanAttachments(ctx))
	now = now.Add(31 * 24 * time.Hour)
	require.NoError(t, service.CleanAttachments(ctx))
	require.True(t, files.Has(stored))
}

func TestReadErrorDoesNotDelete(t *testing.T) {
	ctx := context.Background()
	profile := t.TempDir()
	repo := librarytest.OpenSQLite(t, profile, filepath.Join(profile, "notes.json"))
	files := attachments.New(profile)
	id, _, err := files.Add("file.txt", []byte("unreferenced"))
	require.NoError(t, err)
	now := time.Now().Add(time.Hour)
	require.NoError(t, os.Chtimes(filepath.Join(profile, "attachments", id), now.Add(-90*24*time.Hour), now.Add(-90*24*time.Hour)))
	service := cleanup.New(repo, files, backupLock{}, nil, func() time.Time { return now })
	require.NoError(t, service.CleanAttachments(ctx))
	db, err := sql.Open("sqlite", repo.DBPath())
	require.NoError(t, err)
	defer db.Close()
	_, err = db.Exec(`DROP TABLE attachment_aliases`)
	require.NoError(t, err)
	now = now.Add(31 * 24 * time.Hour)
	require.Error(t, service.CleanAttachments(ctx))
	require.True(t, files.Has(id))
}
