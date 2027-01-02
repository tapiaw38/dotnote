package cloudsync_test

import (
	"context"
	"path/filepath"
	"testing"

	"dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/adapters/integrations/synccloud/memory"
	"dotnote/internal/domain"
	"dotnote/internal/platform/synccrypto"
	"dotnote/internal/usecases/cloudsync"
	"dotnote/internal/usecases/cloudsync/engine"
)

func TestUnusedListNamesTheLastNote(t *testing.T) {
	dir := t.TempDir()
	repo, err := library.OpenRepository(context.Background(), dir, filepath.Join(dir, "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	if err := repo.Initialize(context.Background(), templates.StarterLibrary()); err != nil {
		t.Fatal(err)
	}
	files := attachments.New(dir)
	id, _, err := files.Add("shot.png", []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 31, 21, 196, 137})
	if err != nil {
		t.Fatal(err)
	}
	server := memory.NewServer(0)
	stored := &secrets{}
	service := cloudsync.NewService(repo, engine.AdaptClient(server.Client()), stored, session{}, engine.RealClock{}, files, nil, nil)
	started, err := cloudsync.NewStartSyncSetupUsecase(service).Execute(context.Background(), cloudsync.StartSyncSetupInput{})
	if err != nil {
		t.Fatal(err)
	}
	code, err := synccrypto.ParseRecoveryCode(started.Data.RecoveryCode)
	if err != nil {
		t.Fatal(err)
	}
	group := synccrypto.RecoveryConfirmationGroup(code)
	if _, err := cloudsync.NewConfirmSyncSetupUsecase(service).Execute(context.Background(), cloudsync.ConfirmSyncSetupInput{LastGroup: group}); err != nil {
		t.Fatal(err)
	}
	var noteID string
	if err := repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		noteID = lib.Notes[0].ID
		lib.Notes[0].Title = "Earlier note"
		lib.Notes[0].Body = "![shot](dotnote-asset:" + id + ")"
		lib.Notes[0].UpdatedAt++
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	syncImages(t, service)
	if err := repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		note := lib.NoteByID(noteID)
		note.Revisions = []domain.Revision{{Title: "Earlier note", Body: note.Body, SavedAt: 4}}
		note.Body = "gone"
		note.UpdatedAt++
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	syncImages(t, service)
	listed, err := service.ListUnusedImages(context.Background())
	if err != nil || listed.Count != 1 || listed.Items[0].AttachmentID != id || listed.Items[0].NoteTitle != "Earlier note" {
		t.Fatalf("list %+v %v", listed, err)
	}
	status, err := cloudsync.NewGetSyncStatusUsecase(service).Execute(context.Background(), cloudsync.GetSyncStatusInput{})
	if err != nil || !status.Data.CompressImages {
		t.Fatalf("status %+v %v", status, err)
	}
	if _, err := cloudsync.NewSetSyncImageCompressionUsecase(service).Execute(context.Background(), cloudsync.SetSyncImageCompressionInput{Enabled: false}); err != nil {
		t.Fatal(err)
	}
	status, err = cloudsync.NewGetSyncStatusUsecase(service).Execute(context.Background(), cloudsync.GetSyncStatusInput{})
	if err != nil || status.Data.CompressImages {
		t.Fatalf("disabled %+v %v", status, err)
	}
	deleted, err := cloudsync.NewDeleteUnusedImagesUsecase(service).Execute(context.Background(), cloudsync.DeleteUnusedImagesInput{Items: []cloudsync.UnusedImageRef{{EntityID: listed.Items[0].EntityID, Revision: listed.Items[0].Revision}}})
	if err != nil || deleted.Data.Deleted != 1 {
		t.Fatalf("delete %+v %v", deleted, err)
	}
	service.Close()
}

func TestUnusedListNamesAFileOnlyOnDisk(t *testing.T) {
	dir := t.TempDir()
	repo, err := library.OpenRepository(context.Background(), dir, filepath.Join(dir, "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	if err := repo.Initialize(context.Background(), templates.StarterLibrary()); err != nil {
		t.Fatal(err)
	}
	files := attachments.New(dir)
	id, _, err := files.Add("shot.png", []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 31, 21, 196, 137})
	if err != nil {
		t.Fatal(err)
	}
	server := memory.NewServer(0)
	service := cloudsync.NewService(repo, engine.AdaptClient(server.Client()), &secrets{}, session{}, engine.RealClock{}, files, nil, nil)
	started, err := cloudsync.NewStartSyncSetupUsecase(service).Execute(context.Background(), cloudsync.StartSyncSetupInput{})
	if err != nil {
		t.Fatal(err)
	}
	code, err := synccrypto.ParseRecoveryCode(started.Data.RecoveryCode)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cloudsync.NewConfirmSyncSetupUsecase(service).Execute(context.Background(), cloudsync.ConfirmSyncSetupInput{LastGroup: synccrypto.RecoveryConfirmationGroup(code)}); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		lib.Notes[0].Body = "![shot](dotnote-asset:" + id + ")"
		lib.Notes[0].UpdatedAt++
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	syncImages(t, service)
	if err := repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		lib.Notes[0].Body = "gone"
		lib.Notes[0].Revisions = nil
		lib.Notes[0].UpdatedAt++
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	syncImages(t, service)
	listed, err := service.ListUnusedImages(context.Background())
	if err != nil || listed.Count != 1 || listed.Items[0].AttachmentID != id {
		t.Fatalf("disk %+v %v", listed, err)
	}
	service.Close()
}

func syncImages(t *testing.T, service *cloudsync.Service) {
	t.Helper()
	if _, err := cloudsync.NewSyncNowUsecase(service).Execute(context.Background(), cloudsync.SyncNowInput{}); err != nil {
		t.Fatal(err)
	}
}
