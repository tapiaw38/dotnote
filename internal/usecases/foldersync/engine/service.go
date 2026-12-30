package engine

import (
	"context"
	"dotnote/internal/adapters/datasources/markdownio"
	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"errors"
	"sync"

	"dotnote/internal/domain"
)

type BranchReader interface {
	ReadBranch(string) string
}

type Files interface {
	Resolve(string) (string, error)
	ReadConfig() ([]Binding, error)
	WriteConfig([]Binding) error
	WriteNote(string, string, string) error
	ReadNote(string, string) (string, bool, error)
	Available(string) bool
	Subfolders(string) ([]string, error)
	IsRepository(string) bool
	RemoveNote(string, string) error
	ReadImage(folder, rel string, probe bool) (Image, error)
	SystemFolders() []string
	PathKey(string) string
}

var (
	ErrNoBinding        = apperrors.NewApplicationError(mappings.FolderSyncNoBindingError, nil)
	ErrAmbiguousBinding = apperrors.NewApplicationError(mappings.FolderSyncAmbiguousBindingError, nil)
)

type PausedError struct{ NotebookID string }

func (e *PausedError) Error() string {
	return mappings.FolderSyncPausedError.Message
}

type Binding = domain.FolderBinding

const (
	StateActive = "active"
	StatePaused = "paused"
	StateError  = "error"
)

type FileState = domain.FolderFileState

type Service struct {
	mu      sync.Mutex
	library libraryRepo.Repository
	scanner interface {
		ScanFolder(string) (markdownio.ImportScan, error)
	}
	files        Files
	branchReader BranchReader
	bindings     []Binding
	branches     map[string]string
	dirty        bool
	onImport     func()
	home         string
	private      []string
	missed       map[string]int
	onState      func()
	pollMu       sync.Mutex
	pollCancel   context.CancelFunc
	pollWG       sync.WaitGroup
}

func New(library libraryRepo.Repository, scanner interface {
	ScanFolder(string) (markdownio.ImportScan, error)
}, files Files, branches BranchReader) *Service {
	b, _ := files.ReadConfig()
	for i := range b {
		if b[i].State == "" {
			b[i].State = StateActive
		}
	}
	return &Service{library: library, scanner: scanner, files: files, bindings: b, branchReader: branches, branches: map[string]string{}, missed: map[string]int{}}
}

func (s *Service) Enable(folder, notebookID string, only []string) ([]Binding, error) {
	s.mu.Lock()
	defer s.notifyState(s.states())
	defer s.mu.Unlock()
	resolved, err := s.files.Resolve(folder)
	if err != nil {
		return nil, err
	}
	lib, err := s.library.GetLibrary(context.Background())
	if err != nil {
		return nil, err
	}
	if !lib.HasNotebook(notebookID) {
		return nil, apperrors.NewApplicationError(mappings.FolderSyncNotebookNotFoundError, nil)
	}
	next := []Binding{}
	for _, b := range s.bindings {
		if b.NotebookID != notebookID && b.Folder != resolved {
			next = append(next, b)
		}
	}
	if len(only) == 0 {
		only = nil
	}
	binding := Binding{NotebookID: notebookID, Folder: resolved, Only: only, Files: map[string]FileState{}, State: StateActive}
	delete(s.missed, notebookID)
	next = append(next, binding)
	if err := s.files.WriteConfig(next); err != nil {
		return nil, err
	}
	s.bindings = next
	_, syncErr := s.syncBinding(len(next) - 1)
	if err := errors.Join(syncErr, s.writeConfig()); err != nil {
		return nil, err
	}
	return s.status(), nil
}

func (s *Service) Disable(id string) ([]Binding, error) {
	s.mu.Lock()
	defer s.notifyState(s.states())
	defer s.mu.Unlock()
	next := []Binding{}
	for _, b := range s.bindings {
		if b.NotebookID != id {
			next = append(next, b)
		}
	}
	if err := s.files.WriteConfig(next); err != nil {
		return nil, err
	}
	s.bindings = next
	s.dirty = false
	return s.status(), nil
}
