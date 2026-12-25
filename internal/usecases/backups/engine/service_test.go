package engine_test

import (
	"context"
	"database/sql"
	"dotnote/internal/usecases/library/librarytest"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dotnote/internal/adapters/datasources/backupfiles"
	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"dotnote/internal/platform/search"
	"dotnote/internal/usecases/backups/engine"

	_ "modernc.org/sqlite"
)

func canonicalBackupFixture(t *testing.T) (string, librarytest.Legacy, *engine.Service, string) {
	t.Helper()
	profile := t.TempDir()
	repo, err := librarytest.OpenLegacy(profile, filepath.Join(profile, "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	book := "b"
	lib := &domain.Library{Notebooks: []domain.Notebook{{ID: book, Name: "Book"}}, Notes: []domain.Note{{ID: "n1", NotebookID: &book, Title: "One", Body: "body one", Tags: []string{"tag"}, Status: "Active", UpdatedAt: 1}}}
	if err := repo.Initialize(lib); err != nil {
		t.Fatal(err)
	}
	files := backupfiles.New()
	return profile, repo, engine.New(repo.Repo, files, nil), filepath.Join(t.TempDir(), "backup.sqlite")
}

func TestCreateReadRestoreSQLiteSnapshotAndAtomicRejection(t *testing.T) {
	profile, repo, svc, path := canonicalBackupFixture(t)
	defer repo.Close()
	if err := svc.Create(context.Background(), path, false); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) < 16 || string(raw[:15]) != "SQLite format 3" {
		t.Fatalf("backup is not a SQLite snapshot: %v", err)
	}
	lib, err := svc.Read(context.Background(), path)
	if err != nil || len(lib.Notes) != 1 || lib.Notes[0].Body != "body one" {
		t.Fatalf("read snapshot = %+v err=%v", lib, err)
	}
	current, _ := repo.Load()
	current.Notes[0].Body = "body two"
	if err := repo.Save(current); err != nil {
		t.Fatal(err)
	}
	recovery, err := svc.Restore(context.Background(), path, profile)
	if err != nil {
		t.Fatal(err)
	}
	if recovery == "" {
		t.Fatal("missing recovery snapshot")
	}
	restored, _ := repo.Load()
	if restored.Notes[0].Body != "body one" {
		t.Fatalf("restore did not revert: %q", restored.Notes[0].Body)
	}
	bad := filepath.Join(t.TempDir(), "bad.sqlite")
	_ = os.WriteFile(bad, []byte("not sqlite"), 0o600)
	before, _ := repo.Load()
	if _, err := svc.Restore(context.Background(), bad, profile); err == nil {
		t.Fatal("invalid backup accepted")
	}
	after, _ := repo.Load()
	if after.Notes[0].Body != before.Notes[0].Body {
		t.Fatal("invalid backup modified database")
	}
	blockedProfile := t.TempDir()
	blocker := filepath.Join(blockedProfile, "backups")
	if err := os.WriteFile(blocker, []byte("file blocks recovery dir"), 0o600); err != nil {
		t.Fatal(err)
	}
	current, _ = repo.Load()
	current.Notes[0].Body = "stay"
	if err := repo.Save(current); err != nil {
		t.Fatal(err)
	}
	svcBlocked := engine.New(repo.Repo, backupfiles.New(), nil)
	if _, err := svcBlocked.Restore(context.Background(), path, blockedProfile); err == nil {
		t.Fatal("restore succeeded despite recovery failure")
	}
	final, _ := repo.Load()
	if final.Notes[0].Body != "stay" {
		t.Fatal("database changed despite recovery failure")
	}
}

func TestRestoreCorruptDatabaseFromSnapshotAndRebuildDerived(t *testing.T) {
	profile, repo, svc, backupPath := canonicalBackupFixture(t)
	if err := svc.Create(context.Background(), backupPath, false); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(backupPath)
	stripped := stripDerivedFromSnapshot(t, raw)
	_ = os.WriteFile(backupPath, stripped, 0o600)
	repo.Close()
	_ = os.Remove(filepath.Join(profile, "library.sqlite-wal"))
	_ = os.Remove(filepath.Join(profile, "library.sqlite-shm"))
	corrupt := []byte("corrupt canonical database")
	if err := os.WriteFile(filepath.Join(profile, "library.sqlite"), corrupt, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := librarytest.OpenLegacy(profile, filepath.Join(profile, "notes.json")); err == nil {
		t.Fatal("corrupt database opened")
	}
	blocked := librarytest.Legacy{Repo: libraryrepo.BlockedAt(profile, filepath.Join(profile, "notes.json"), errors.New("corrupt database"))}
	t.Cleanup(func() { _ = blocked.Close() })
	restoreSvc := engine.New(blocked.Repo, backupfiles.New(), nil)
	recovery, err := restoreSvc.Restore(context.Background(), backupPath, profile)
	if err != nil {
		t.Fatalf("restore from snapshot failed: %v", err)
	}
	if recovery == "" {
		t.Fatal("corrupt DB recovery copy missing")
	}
	lib, err := blocked.Load()
	if err != nil || len(lib.Notes) != 1 || lib.Notes[0].Title != "One" {
		t.Fatalf("restored canonical library = %+v err=%v", lib, err)
	}
	counts, err := blocked.Counts()
	if err != nil || counts.Tags["tag"] != 1 {
		t.Fatalf("derived counts not regenerated: %+v err=%v", counts, err)
	}
	found, err := blocked.Search(search.Options{Search: "tag:tag"})
	if err != nil || len(found) != 1 {
		t.Fatalf("search after restore = %+v err=%v", found, err)
	}
}

func stripDerivedFromSnapshot(t *testing.T, raw []byte) []byte {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "snap.sqlite")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := sqlOpen(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DROP TABLE notes_fts`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM counts`); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func sqlOpen(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err == nil {
		db.SetMaxOpenConns(1)
	}
	return db, err
}

var _ = strings.Contains
