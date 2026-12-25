package engine_test

import (
	"bytes"
	"context"
	"dotnote/internal/usecases/library/librarytest"
	"path/filepath"
	"testing"

	attachmentfiles "dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/datasources/backupfiles"
	"dotnote/internal/domain"
	"dotnote/internal/usecases/backups/engine"
)

func TestSQLiteBackupRestoresAttachmentsInFreshProfile(t *testing.T) {
	profile, repo, _, path := canonicalBackupFixture(t)
	defer repo.Close()
	store := attachmentfiles.New(profile)
	blob := []byte("a fictional attachment stored only in a revision")
	id, _, err := store.Add("fixture.bin", blob)
	if err != nil {
		t.Fatal(err)
	}
	lib, err := repo.Load()
	if err != nil {
		t.Fatal(err)
	}
	lib.Notes[0].Revisions = []domain.Revision{{Title: "revision", Body: "[file](dotnote-asset:" + id + ")", SavedAt: 2}}
	if err := repo.Save(lib); err != nil {
		t.Fatal(err)
	}
	if err := engine.New(repo.Repo, backupfiles.New(), store).Create(context.Background(), path, false); err != nil {
		t.Fatal(err)
	}

	dest := t.TempDir()
	restored, err := librarytest.OpenLegacy(dest, filepath.Join(dest, "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	destStore := attachmentfiles.New(dest)
	if _, err := engine.New(restored.Repo, backupfiles.New(), destStore).Restore(context.Background(), path, dest); err != nil {
		t.Fatal(err)
	}
	got, err := destStore.Read(id)
	if err != nil || !bytes.Equal(got, blob) {
		t.Fatalf("attachment not restored: %v", err)
	}
}
