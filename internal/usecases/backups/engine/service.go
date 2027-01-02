package engine

import (
	"context"
	"dotnote/internal/adapters/datasources/backupfiles"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"errors"
	"os"
	"sync"
	"time"

	"dotnote/internal/domain"
)

const Limit = 128 << 20

var errSize = apperrors.NewApplicationError(mappings.BackupSizeLimitError, nil)

type LibraryFiles interface {
	SnapshotBytes(context.Context) ([]byte, error)
	RestoreSnapshotBytes(context.Context, []byte) error
	SnapshotLibrary(context.Context, []byte) (*domain.Library, error)
	HasLibrary(context.Context) error
	DatabaseBytes(context.Context) ([]byte, error)
	OwnsFile(path string) bool
}
type BackupFiles interface {
	ReadBackup(path string, limit int64) ([]byte, error)
	WriteBackup(path string, data []byte, replace bool) error
	WriteRecovery(profile, name string, data []byte) (string, error)
	Bundle(raw []byte, blobs []backupfiles.Blob, missing []string) ([]byte, error)
	Unbundle(raw []byte) ([]backupfiles.Blob, error)
	MissingAttachments(raw []byte) ([]string, error)
	AttachmentAliases(raw []byte) (map[string]string, error)
}
type AttachmentFiles interface {
	Read(string) ([]byte, error)
	Put(string, []byte) error
	Verify(string, []byte) error
	ReferencedIDs(string) []string
}
type Service struct {
	operation   sync.Mutex
	library     LibraryFiles
	files       BackupFiles
	attachments AttachmentFiles
	now         func() time.Time
}

func New(library LibraryFiles, files BackupFiles, attachments AttachmentFiles) *Service {
	return &Service{library: library, files: files, attachments: attachments, now: time.Now}
}

func (s *Service) HasLibrary() error { return s.library.HasLibrary(context.Background()) }

func (s *Service) Create(ctx context.Context, path string, replace bool) error {
	s.operation.Lock()
	defer s.operation.Unlock()
	if s.library.OwnsFile(path) {
		return apperrors.NewApplicationError(mappings.BackupLiveLibraryError, nil)
	}
	data, err := s.library.SnapshotBytes(ctx)
	if err != nil {
		return err
	}
	data, err = s.embedAttachments(ctx, data)
	if err != nil {
		return err
	}
	if len(data) > Limit {
		return errSize
	}
	return s.files.WriteBackup(path, data, replace)
}

func (s *Service) readBackup(path string) ([]byte, error) {
	if s.library.OwnsFile(path) {
		return nil, apperrors.NewApplicationError(mappings.BackupLiveLibraryError, nil)
	}
	return s.files.ReadBackup(path, Limit)
}

func (s *Service) Read(ctx context.Context, path string) (*domain.Library, error) {
	raw, err := s.readBackup(path)
	if err != nil {
		return nil, err
	}
	if len(raw) > Limit {
		return nil, apperrors.NewApplicationError(mappings.BackupSizeLimitError, nil)
	}
	lib, err := s.library.SnapshotLibrary(ctx, raw)
	if err != nil {
		return nil, err
	}
	if _, err := s.readAttachments(raw, lib); err != nil {
		return nil, err
	}
	return lib, nil
}

func (s *Service) Restore(ctx context.Context, path, profile string) (string, error) {
	s.operation.Lock()
	defer s.operation.Unlock()
	raw, err := s.readBackup(path)
	if err != nil {
		return "", err
	}
	if len(raw) > Limit {
		return "", apperrors.NewApplicationError(mappings.BackupSizeLimitError, nil)
	}
	lib, err := s.library.SnapshotLibrary(ctx, raw)
	if err != nil {
		return "", err
	}
	blobs, err := s.readAttachments(raw, lib)
	if err != nil {
		return "", err
	}
	recovery := ""
	current, snapErr := s.library.SnapshotBytes(ctx)
	if snapErr == nil {
		current, err = s.embedAttachments(ctx, current)
		if err != nil {
			return "", err
		}
		recovery, err = s.files.WriteRecovery(profile, "before-restore", current)
		if err != nil {
			return "", err
		}
	} else {
		if rawDB, readErr := s.library.DatabaseBytes(ctx); readErr == nil {
			recovery, err = s.files.WriteRecovery(profile, "before-restore.raw", rawDB)
			if err != nil {
				return "", err
			}
		} else if !errors.Is(readErr, os.ErrNotExist) {
			return "", readErr
		}
	}
	for id, blob := range blobs {
		if err := s.attachments.Put(id, blob); err != nil {
			return "", err
		}
	}
	if err := s.library.RestoreSnapshotBytes(ctx, raw); err != nil {
		return "", err
	}
	return recovery, nil
}
