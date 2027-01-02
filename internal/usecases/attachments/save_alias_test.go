package attachments_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	attachmentsRepo "dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/datasources/repositories"
	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/attachments"
)

func TestSaveAsWritesAliasedCopyExtension(t *testing.T) {
	profile := t.TempDir()
	repo, err := library.OpenRepository(context.Background(), profile, filepath.Join(profile, "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	if err := repo.Initialize(context.Background(), templates.StarterLibrary()); err != nil {
		t.Fatal(err)
	}
	store := attachmentsRepo.New(profile)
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
	if err := repo.SaveAttachmentAlias(context.Background(), source, stored); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "shot.png")
	factory := appcontext.NewFactory(&repositories.Repositories{Library: repo, Attachments: store}, nil, appcontext.Config{})
	_, err = attachments.NewSaveAttachmentUsecase(factory).Execute(context.Background(), attachments.SaveAttachmentInput{
		URI:  "dotnote-asset:" + source,
		Name: "shot.png",
		ChoosePath: func(defaultName string) (string, error) {
			if filepath.Ext(defaultName) != ".jpg" {
				t.Fatalf("default %s", defaultName)
			}
			return dest, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	got, readErr := os.ReadFile(dest)
	if readErr != nil || string(got) != string(copyBytes) {
		t.Fatalf("saved %v", readErr)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dest), "shot.jpg")); err == nil {
		t.Fatal("rewrote chosen path")
	}
}
