package mobile

import (
	"context"
	"os"

	attachmentsRepo "dotnote/internal/adapters/datasources/attachments"
	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	keyringstore "dotnote/internal/adapters/integrations/keyring"
	wailsadapter "dotnote/internal/adapters/wails"
	backups "dotnote/internal/usecases/backups/engine"
	"dotnote/internal/usecases/cleanup"
	"dotnote/internal/usecases/cloudsync"
)

type Events interface {
	Emit(name string, payload string)
}

type Secrets interface {
	Get(id string) (string, error)
	Set(id string, value string) error
	Delete(id string) error
}

type Session struct {
	Profile     string
	App         *wailsadapter.App
	Library     *wailsadapter.LibraryAPI
	Settings    *wailsadapter.SettingsAPI
	UIState     *wailsadapter.UIStateAPI
	Markdown    *wailsadapter.MarkdownAPI
	Attachments *wailsadapter.AttachmentAPI
	AI          *wailsadapter.AIAPI
	Account     *wailsadapter.AccountAPI
	CloudSync   *wailsadapter.CloudSyncAPI
	WebPage     *wailsadapter.WebPageAPI
	media       attachmentsRepo.Repository
	library     libraryrepo.Repository
	sync        *cloudsync.Service
	backup      *backups.Automatic
	cleanup     *cleanup.Scheduler
	lock        *os.File
}

func (s *Session) Media(id string) ([]byte, string, error) {
	real, _, err := attachmentsRepo.ResolveCited(s.media, func(sourceID string) (string, bool, error) {
		if s.library == nil {
			return "", false, nil
		}
		return s.library.AttachmentAlias(context.Background(), sourceID)
	}, id)
	if err != nil {
		return nil, "", err
	}
	return s.media.ReadMedia(real)
}

func (s *Session) Pause() {
	if s == nil || s.backup == nil {
		return
	}
	s.backup.Flush()
}

func (s *Session) Resume() {
	if s != nil && s.cleanup != nil {
		s.cleanup.Resume()
	}
}

func (s *Session) Close() error {
	if s == nil {
		return nil
	}
	if s.cleanup != nil {
		s.cleanup.Close()
		s.cleanup = nil
	}
	if s.sync != nil {
		s.sync.Close()
		s.sync = nil
	}
	if s.backup != nil {
		s.backup.Flush()
		s.backup = nil
	}
	var err error
	if s.library != nil {
		err = s.library.Close()
		s.library = nil
	}
	if s.lock != nil {
		_ = s.lock.Close()
		s.lock = nil
	}
	keyringstore.UseHost(nil)
	return err
}
