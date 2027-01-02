package engine

import (
	"context"
	"time"

	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"dotnote/internal/platform/synccrypto"
)

type Session interface {
	CurrentUserID(context.Context) (string, error)
}

type Secrets interface {
	SaveLibraryKey(synccrypto.LibraryKey) error
	LoadLibraryKey() (synccrypto.LibraryKey, error)
	DeleteLibraryKey() error
	SaveRecoveryCode(synccrypto.RecoveryCode) error
	LoadRecoveryCode() (synccrypto.RecoveryCode, error)
	DeleteRecoveryCode() error
}

type Clock interface {
	Now() time.Time
	Sleep(context.Context, time.Duration) error
	After(time.Duration) <-chan time.Time
}

type Object struct {
	ID   string
	Data []byte
}

type Change struct {
	EntityID     string
	BaseRevision int64
	ObjectID     string
	Deleted      bool
}

type Result struct {
	EntityID string
	Status   string
	Revision int64
	Seq      int64
	ObjectID string
	Deleted  bool
}

type RemoteChange struct {
	EntityID string
	Revision int64
	Seq      int64
	ObjectID string
	Deleted  bool
}

type ChangesPage struct {
	Changes []RemoteChange
	Next    int64
	HasMore bool
}

type RemoteLibrary struct {
	LibraryID      string
	KeyID          string
	RecoverySalt   string
	WrappedKey     string
	LastSeq        int64
	CompressImages *bool
}

type Client interface {
	GetLibrary(context.Context) (*RemoteLibrary, error)
	CreateLibrary(context.Context, RemoteLibrary) (*RemoteLibrary, error)
	DeleteLibrary(context.Context, string) error
	Upload(context.Context, string, []Object) error
	Commit(context.Context, string, []Change) ([]Result, error)
	Changes(context.Context, string, int64) (ChangesPage, error)
	Download(context.Context, string, []string) ([]Object, error)
}

type Store interface {
	GetLibrary(context.Context) (*domain.Library, error)
	UpdateLibrary(context.Context, func(*domain.Library) (bool, error)) error
	SyncState(context.Context) (domain.SyncState, error)
	EnableSync(context.Context, string, string) error
	DisableSync(context.Context) error
	ListSyncPending(context.Context) ([]domain.SyncPending, error)
	ListSyncBases(context.Context) ([]domain.SyncBase, error)
	ListSyncInflight(context.Context) ([]library.SyncInflight, error)
	SaveSyncInflight(context.Context, string, library.SyncInflight) error
	ClearSyncInflight(context.Context, string, string) error
	ApplyRemote(context.Context, string, []domain.SyncBase, domain.SyncApply) error
	ConfirmSync(context.Context, string, string, string, int64, int64, string) error
	SaveSyncBase(context.Context, string, string, string, int64, string) error
	AdvanceSyncCursor(context.Context, string, int64) error
	CountSyncPending(context.Context) (int, error)
	CountSyncConflicts(context.Context) (int, error)
	LastSyncedAt(context.Context) (*int64, error)
	SaveLastSyncedAt(context.Context, string, int64) error
	StarterIDs(context.Context) ([]string, []string, error)
	ListSyncBlobs(context.Context) ([]library.SyncBlob, error)
	SaveSyncBlob(context.Context, string, library.SyncBlob) error
	SetSyncBlobUnreferenced(context.Context, string, string, int64) error
}

type Files interface {
	Has(string) bool
	Read(string) ([]byte, error)
	Put(string, []byte) error
	ReferencedIDs(string) []string
}

type ImageShrinker interface {
	Shrink([]byte) ([]byte, bool, error)
}

type ImageCompression interface {
	Enabled() bool
}

type AttachmentAliases interface {
	SaveAttachmentAlias(context.Context, string, string) error
	AttachmentAlias(context.Context, string) (string, bool, error)
}
