package cloudsync_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/adapters/integrations/synccloud"
	"dotnote/internal/adapters/integrations/synccloud/memory"
	"dotnote/internal/platform/synccrypto"
	"dotnote/internal/usecases/cloudsync"
	"dotnote/internal/usecases/cloudsync/engine"
)

type session struct{}

func (session) CurrentUserID(context.Context) (string, error) { return "user", nil }

type secrets struct {
	key  *synccrypto.LibraryKey
	code *synccrypto.RecoveryCode
}

func (s *secrets) SaveLibraryKey(key synccrypto.LibraryKey) error { s.key = &key; return nil }
func (s *secrets) LoadLibraryKey() (synccrypto.LibraryKey, error) {
	if s.key == nil {
		return synccrypto.LibraryKey{}, synccloud.ErrKeyring
	}
	return *s.key, nil
}
func (s *secrets) DeleteLibraryKey() error { s.key = nil; return nil }
func (s *secrets) SaveRecoveryCode(code synccrypto.RecoveryCode) error {
	s.code = &code
	return nil
}
func (s *secrets) LoadRecoveryCode() (synccrypto.RecoveryCode, error) {
	if s.code == nil {
		return synccrypto.RecoveryCode{}, synccloud.ErrKeyring
	}
	return *s.code, nil
}
func (s *secrets) DeleteRecoveryCode() error { s.code = nil; return nil }

func TestSetupJoinAndRecovery(t *testing.T) {
	server := memory.NewServer(0)
	client := engine.AdaptClient(server.Client())
	firstSecrets := &secrets{}
	first := newService(t, client, firstSecrets)
	started, err := cloudsync.NewStartSyncSetupUsecase(first).Execute(context.Background(), cloudsync.StartSyncSetupInput{})
	if err != nil || started.Data.Mode != "new" || started.Data.RecoveryCode == "" {
		t.Fatalf("%+v %v", started, err)
	}
	code, parseErr := synccrypto.ParseRecoveryCode(started.Data.RecoveryCode)
	if parseErr != nil {
		t.Fatal(parseErr)
	}
	group := synccrypto.RecoveryConfirmationGroup(code)
	typed := " " + strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(group, "0", "O"), "1", "I")) + " "
	if _, err := cloudsync.NewConfirmSyncSetupUsecase(first).Execute(context.Background(), cloudsync.ConfirmSyncSetupInput{LastGroup: typed}); err != nil {
		t.Fatal(err)
	}
	first.Close()
	second := newService(t, client, &secrets{})
	joined, err := cloudsync.NewStartSyncSetupUsecase(second).Execute(context.Background(), cloudsync.StartSyncSetupInput{})
	if err != nil || joined.Data.Mode != "join" {
		t.Fatalf("%+v %v", joined, err)
	}
	if _, err := cloudsync.NewJoinSyncUsecase(second).Execute(context.Background(), cloudsync.JoinSyncInput{Code: started.Data.RecoveryCode + "0"}); err == nil {
		t.Fatal("changed code accepted")
	}
	if _, err := cloudsync.NewJoinSyncUsecase(second).Execute(context.Background(), cloudsync.JoinSyncInput{Code: started.Data.RecoveryCode}); err != nil {
		t.Fatal(err)
	}
	second.Close()
	holder := newService(t, client, firstSecrets)
	resumed, err := cloudsync.NewStartSyncSetupUsecase(holder).Execute(context.Background(), cloudsync.StartSyncSetupInput{})
	if err != nil || resumed.Data.Mode != "resume" {
		t.Fatalf("%+v %v", resumed, err)
	}
	holder.Close()
	remote, getErr := client.GetLibrary(context.Background())
	if getErr != nil || remote == nil {
		t.Fatalf("library %+v %v", remote, getErr)
	}
	if err := client.DeleteLibrary(context.Background(), remote.LibraryID); err != nil {
		t.Fatal(err)
	}
	fresh := newService(t, client, firstSecrets)
	again, err := cloudsync.NewStartSyncSetupUsecase(fresh).Execute(context.Background(), cloudsync.StartSyncSetupInput{})
	if err != nil || again.Data.Mode != "new" || again.Data.RecoveryCode == "" {
		t.Fatalf("%+v %v", again, err)
	}
	fresh.Close()
}

func newService(t *testing.T, client engine.Client, stored *secrets) *cloudsync.Service {
	t.Helper()
	dir := t.TempDir()
	repo, err := library.OpenRepository(context.Background(), dir, filepath.Join(dir, "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	if err := repo.Initialize(context.Background(), templates.StarterLibrary()); err != nil {
		t.Fatal(err)
	}
	return cloudsync.NewService(repo, client, stored, session{}, engine.RealClock{}, nil, nil, nil)
}
