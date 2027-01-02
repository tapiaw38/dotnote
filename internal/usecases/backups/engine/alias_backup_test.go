package engine_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	attachmentfiles "dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/datasources/backupfiles"
	"dotnote/internal/usecases/backups/engine"
	"dotnote/internal/usecases/library/librarytest"
)

func TestAliasBackupRestoresCompressedCopy(t *testing.T) {
	profile, repo, _, path := canonicalBackupFixture(t)
	defer repo.Close()
	store := attachmentfiles.New(profile)
	source, _, err := store.Add("shot.png", []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 31, 21, 196, 137})
	if err != nil {
		t.Fatal(err)
	}
	copyBytes := []byte{0xff, 0xd8, 0xff, 0xd9, 0x00}
	stored, _, err := store.Add("shot.jpg", copyBytes)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(profile, "attachments", source)); err != nil {
		t.Fatal(err)
	}
	if err := repo.Repo.SaveAttachmentAlias(context.Background(), source, stored); err != nil {
		t.Fatal(err)
	}
	lib, err := repo.Load()
	if err != nil {
		t.Fatal(err)
	}
	lib.Notes[0].Body = "![shot](dotnote-asset:" + source + ")"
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
	got, err := destStore.Read(stored)
	if err != nil || !bytes.Equal(got, copyBytes) {
		t.Fatalf("copy not restored: %v", err)
	}
	alias, found, err := restored.Repo.AttachmentAlias(context.Background(), source)
	if err != nil || !found || alias != stored {
		t.Fatalf("alias %s %v %v", alias, found, err)
	}
	if _, err := destStore.Read(source); err == nil {
		t.Fatal("original unexpectedly restored")
	}
	real, aliased, err := attachmentfiles.ResolveCited(destStore, func(id string) (string, bool, error) {
		return restored.Repo.AttachmentAlias(context.Background(), id)
	}, source)
	if err != nil || !aliased || real != stored {
		t.Fatalf("restored image %s %v %v", real, aliased, err)
	}
	shown, err := destStore.Read(real)
	if err != nil || !bytes.Equal(shown, copyBytes) {
		t.Fatal("restored image unreadable")
	}
}
