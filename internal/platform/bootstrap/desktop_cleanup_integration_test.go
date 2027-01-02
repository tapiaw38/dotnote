package bootstrap_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestDesktopCleanupIntegration(t *testing.T) {
	binary := os.Getenv("DOTNOTE_DESKTOP_BINARY")
	if binary == "" {
		t.Skip("desktop binary not configured")
	}
	root := t.TempDir()
	profile := filepath.Join(root, "profile")
	require.NoError(t, os.MkdirAll(profile, 0700))
	ctx := context.Background()
	repo, err := library.OpenRepository(ctx, profile, filepath.Join(profile, "notes.json"))
	require.NoError(t, err)
	require.NoError(t, repo.Initialize(ctx, templates.StarterLibrary()))
	old := time.Now().Add(-60 * 24 * time.Hour)
	deleted := float64(old.UnixMilli())
	require.NoError(t, repo.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		note := lib.Notes[0].Clone()
		note.ID, note.DeletedAt = "expired-desktop-fixture", &deleted
		lib.Notes = append(lib.Notes, note)
		return true, nil
	}))
	files := attachments.New(profile)
	id, _, err := files.Add("test.txt", []byte("desktop cleanup fixture"))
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
	cmd := exec.Command(binary, "--user-data-dir", profile)
	cmd.Env = append(os.Environ(), "XDG_CONFIG_HOME="+filepath.Join(root, "config"), "XDG_DATA_HOME="+filepath.Join(root, "data"), "XDG_CACHE_HOME="+filepath.Join(root, "cache"))
	require.NoError(t, cmd.Start())
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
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
		return query.QueryRow(`SELECT count(*) FROM notes WHERE id='expired-desktop-fixture'`).Scan(&count) == nil && count == 0
	}, 10*time.Second, 20*time.Millisecond)
}
