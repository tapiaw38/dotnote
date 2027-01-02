package synccloud

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"
)

var (
	ErrTemporary       = errors.New("cloud sync temporarily unavailable")
	ErrSession         = errors.New("cloud sync requires a session")
	ErrPlan            = errors.New("cloud sync plan unavailable")
	ErrFreeEnded       = errors.New("cloud sync free month ended")
	ErrQuota           = errors.New("cloud sync quota exceeded")
	ErrLibraryMismatch = errors.New("cloud library mismatch")
	ErrLibraryMissing  = errors.New("cloud library not found")
	ErrObjectMissing   = errors.New("cloud object not found")
	ErrLibraryExists   = errors.New("cloud library already exists")
	ErrObjectInvalid   = errors.New("cloud sync object invalid")
	ErrKeyring         = errors.New("cloud sync keyring unavailable")
	ErrUnavailable     = errors.New("cloud sync feature unavailable")
)

type Library struct {
	LibraryID      string `json:"library_id"`
	KeyID          string `json:"key_id"`
	RecoverySalt   string `json:"recovery_salt"`
	WrappedKey     string `json:"wrapped_key"`
	LastSeq        int64  `json:"last_seq"`
	CompressImages *bool  `json:"compress_images,omitempty"`
}

func (Library) Format(state fmt.State, verb rune) { _, _ = io.WriteString(state, "[REDACTED]") }

type Object struct {
	ID   string
	Data []byte
}

type Change struct {
	EntityID     string `json:"entity_id"`
	BaseRevision int64  `json:"base_revision"`
	ObjectID     string `json:"object_id,omitempty"`
	Deleted      bool   `json:"deleted"`
}

type Result struct {
	EntityID string `json:"entity_id"`
	Status   string `json:"status"`
	Revision int64  `json:"revision"`
	Seq      int64  `json:"seq,omitempty"`
	ObjectID string `json:"object_id,omitempty"`
	Deleted  bool   `json:"deleted"`
}

type RemoteChange struct {
	EntityID  string    `json:"entity_id"`
	Revision  int64     `json:"revision"`
	Seq       int64     `json:"seq"`
	ObjectID  string    `json:"object_id,omitempty"`
	Deleted   bool      `json:"deleted"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ChangesPage struct {
	Changes []RemoteChange `json:"changes"`
	Next    int64          `json:"next"`
	HasMore bool           `json:"has_more"`
}

type Client interface {
	GetLibrary(context.Context) (*Library, error)
	CreateLibrary(context.Context, Library) (*Library, error)
	DeleteLibrary(context.Context, string) error
	Upload(context.Context, string, []Object) error
	Commit(context.Context, string, []Change) ([]Result, error)
	Changes(context.Context, string, int64) (ChangesPage, error)
	Download(context.Context, string, []string) ([]Object, error)
	GetPreferences(context.Context) (bool, error)
	PutPreferences(context.Context, bool) (bool, error)
	ReportUnused(context.Context, string, []UnusedItem) (int, error)
	ListUnused(context.Context) (UnusedList, error)
	DeleteUnused(context.Context, []UnusedRef) (UnusedDelete, error)
}

type UnusedItem struct {
	EntityID string `json:"entity_id"`
	Revision int64  `json:"revision"`
	Since    int64  `json:"since"`
}

type UnusedRef struct {
	EntityID string `json:"entity_id"`
	Revision int64  `json:"revision"`
}

type UnusedEntry struct {
	EntityID  string `json:"entity_id"`
	Revision  int64  `json:"revision"`
	SizeBytes int64  `json:"size_bytes"`
	Since     int64  `json:"since"`
}

type UnusedList struct {
	Count      int           `json:"count"`
	Bytes      int64         `json:"bytes"`
	ReportedAt *int64        `json:"reported_at"`
	Items      []UnusedEntry `json:"items"`
}

type UnusedDelete struct {
	Deleted    int   `json:"deleted"`
	Skipped    int   `json:"skipped"`
	FreedBytes int64 `json:"freed_bytes"`
}
