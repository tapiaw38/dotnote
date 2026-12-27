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
		states       map[string]noteState
		seqs         map[string]float64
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
