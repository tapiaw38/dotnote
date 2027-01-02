package library

import (
	"context"
	"database/sql"
	"sync"
	"time"

	"dotnote/internal/domain"

	_ "modernc.org/sqlite"
)

//go:generate mockgen -source=repository.go -destination=mocks/repository_mock.go -package=mocks

type (
	Repository interface {
		GetLibrary(context.Context) (*domain.Library, error)
		SaveLibrary(context.Context, *domain.Library) error
		UpdateLibrary(context.Context, func(*domain.Library) (bool, error)) error
		PurgeTrash(context.Context, time.Time) error
		CleanAttachments(context.Context, func(*domain.Library, map[string]string, map[string]int64) (AttachmentCleanupChanges, error)) error
		Initialize(context.Context, *domain.Library) error
		GetNote(context.Context, GetNoteFilterOptions) (*domain.Note, error)
		ListNotes(context.Context, ListNotesFilterOptions) ([]domain.Note, error)
		ListLinkCandidates(context.Context, ListLinkCandidatesFilterOptions) ([]domain.Note, error)
		UpdateNoteText(context.Context, string, time.Time, func(*domain.Note) error) error
		Counts(context.Context) (Counts, error)
		HasLibrary(context.Context) error
		SnapshotBytes(context.Context) ([]byte, error)
		SnapshotLibrary(context.Context, []byte) (*domain.Library, error)
		RestoreSnapshotBytes(context.Context, []byte) error
		SyncState(context.Context) (domain.SyncState, error)
		EnableSync(context.Context, string, string) error
		DisableSync(context.Context) error
		ListSyncPending(context.Context) ([]domain.SyncPending, error)
		ApplyRemote(context.Context, string, []domain.SyncBase, domain.SyncApply) error
		ConfirmSync(context.Context, string, string, string, int64, int64, string) error
		SaveSyncBase(context.Context, string, string, string, int64, string) error
		AdvanceSyncCursor(context.Context, string, int64) error
		CountSyncPending(context.Context) (int, error)
		CountSyncConflicts(context.Context) (int, error)
		LastSyncedAt(context.Context) (*int64, error)
		SaveLastSyncedAt(context.Context, string, int64) error
		StarterIDs(context.Context) ([]string, []string, error)
		ListSyncBases(context.Context) ([]domain.SyncBase, error)
		ListSyncInflight(context.Context) ([]SyncInflight, error)
		SaveSyncInflight(context.Context, string, SyncInflight) error
		ClearSyncInflight(context.Context, string, string) error
		ListSyncBlobs(context.Context) ([]SyncBlob, error)
		SaveSyncBlob(context.Context, string, SyncBlob) error
		SetSyncBlobUnreferenced(context.Context, string, string, int64) error
		SaveAttachmentAlias(context.Context, string, string) error
		AttachmentAlias(context.Context, string) (string, bool, error)
		DatabaseBytes(context.Context) ([]byte, error)
		OwnsFile(string) bool
		ReadRaw(context.Context) ([]byte, error)
		WriteRaw(context.Context, []byte) error
		Notice() string
		DBPath() string
		Close() error
	}

	repository struct {
		writeMu      sync.Mutex
		mu           sync.Mutex
		db           *sql.DB
		path         string
		profileDir   string
		notesPath    string
		err          error
		notebooksSig string
		templatesSig string
		activitySig  string
		dedupeSig    string
		initialized  bool
		derivedNote  string
	}

	GetNoteFilterOptions struct {
		ID string
	}

	ListLinkCandidatesFilterOptions struct {
		TargetID string
	}

	ListNotesFilterOptions struct {
		NotebookID *string
		Search     string
		Tag        string
		Status     string
		PinnedOnly bool
		Order      string
	}
)
