package engine_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	attachmentfiles "dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/datasources/backupfiles"
	"dotnote/internal/usecases/backups/engine"
	"dotnote/internal/usecases/library/librarytest"
)

func TestBackupNotesMissingAttachmentAndRestores(t *testing.T) {
	profile, repo, _, path := canonicalBackupFixture(t)
	defer repo.Close()
	store := attachmentfiles.New(profile)
	id, _, err := store.Add("gone.bin", []byte("missing later"))
	if err != nil {
		t.Fatal(err)
	}
	lib, err := repo.Load()
	if err != nil {
		t.Fatal(err)
	}
	lib.Notes[0].Body = "[file](dotnote-asset:" + id + ")"
	if err := repo.Save(lib); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(profile, "attachments", id)); err != nil {
		t.Fatal(err)
	}
	svc := engine.New(repo.Repo, backupfiles.New(), store)
	if err := svc.Create(context.Background(), path, false); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Read(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	dest := t.TempDir()
	restored, err := librarytest.OpenLegacy(dest, filepath.Join(dest, "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if _, err := engine.New(restored.Repo, backupfiles.New(), attachmentfiles.New(dest)).Restore(context.Background(), path, dest); err != nil {
		t.Fatal(err)
	}
	got, err := restored.Load()
	if err != nil || got.Notes[0].Body != lib.Notes[0].Body {
		t.Fatalf("restore %+v %v", got, err)
	}
}

func TestBackupDamagedAttachmentStillFails(t *testing.T) {
	profile, repo, _, path := canonicalBackupFixture(t)
	defer repo.Close()
	store := attachmentfiles.New(profile)
	id, _, err := store.Add("bad.bin", []byte("good"))
	if err != nil {
		t.Fatal(err)
	}
	lib, err := repo.Load()
	if err != nil {
		t.Fatal(err)
	}
	lib.Notes[0].Body = "[file](dotnote-asset:" + id + ")"
	if err := repo.Save(lib); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profile, "attachments", id), []byte("damaged"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := engine.New(repo.Repo, backupfiles.New(), store).Create(context.Background(), path, false); err == nil {
		t.Fatal("damaged attachment accepted")
	}
}
