package engine

import (
	"context"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"maps"
	"slices"

	"dotnote/internal/domain"
)

type syncTarget struct {
	index int
	path  string
}

func (s *Service) SyncNote(noteID string, expectedUpdatedAt float64, authorize func() bool) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lib, err := s.library.GetLibrary(context.Background())
	if err != nil {
		return "", err
	}
	note, err := syncableNote(lib, noteID, expectedUpdatedAt)
	if err != nil {
		return "", err
	}
	target, err := s.syncTargetLocked(lib, note)
	if err != nil {
		return "", err
	}
	binding := s.bindings[target.index]
	current, exists, err := s.checkDestinationLocked(lib, binding, note, target.path)
	if err != nil {
		return "", err
	}
	if authorize != nil && !authorize() {
		return "", apperrors.NewApplicationError(mappings.FolderSyncRevokedError, nil)
	}
	if !exists || current != note.Body {
		if err := s.writeVerifiedLocked(binding, target.path, note.Body); err != nil {
			return "", err
		}
	}
	if err := s.recordSyncedLocked(target, note); err != nil {
		return "", err
	}
	return target.path, nil
}

func syncableNote(lib *domain.Library, noteID string, expectedUpdatedAt float64) (*domain.Note, error) {
	var note *domain.Note
	for i := range lib.Notes {
		if lib.Notes[i].ID == noteID && lib.Notes[i].DeletedAt == nil {
			note = &lib.Notes[i]
			break
		}
	}
	if note == nil || note.UpdatedAt != expectedUpdatedAt {
		return nil, apperrors.NewApplicationError(mappings.FolderSyncStaleNoteError, nil)
	}
	if note.ConflictCopy {
		return nil, apperrors.NewApplicationError(mappings.FolderSyncConflictCopyError, nil)
	}
	return note, nil
}

func (s *Service) syncTargetLocked(lib *domain.Library, note *domain.Note) (syncTarget, error) {
	books := map[string]domain.Notebook{}
	for _, book := range lib.Notebooks {
		books[book.ID] = book
	}
	var targets []syncTarget
	for i, binding := range s.bindings {
		if note.NotebookID == nil || !insideNotebook(books, note.NotebookID, binding.NotebookID) {
			continue
		}
		path := notePath(books, binding.NotebookID, *note)
		if path != "" {
			legacy := noteFile(legacySafe, books, binding.NotebookID, *note)
			if _, exists, err := s.files.ReadNote(binding.Folder, legacy); legacy != path && err == nil && exists {
				path = legacy
			}
			path = s.filePath(binding, note.ID, path)
		}
		if skipped(binding, note.ID) {
			return syncTarget{}, apperrors.NewApplicationError(mappings.FolderSyncNoteSkippedError, nil)
		}
		if path != "" && (binding.Only == nil || slices.Contains(binding.Only, path)) {
			targets = append(targets, syncTarget{index: i, path: path})
		}
	}
	if len(targets) == 0 {
		return syncTarget{}, ErrNoBinding
	}
	if len(targets) > 1 {
		return syncTarget{}, ErrAmbiguousBinding
	}
	return targets[0], nil
}

func insideNotebook(books map[string]domain.Notebook, notebookID *string, root string) bool {
	for id := notebookID; id != nil; {
		book, ok := books[*id]
		if !ok {
			break
		}
		if *id == root {
			return true
		}
		id = book.ParentID
	}
	return false
}

func (s *Service) checkDestinationLocked(lib *domain.Library, binding Binding, note *domain.Note, path string) (string, bool, error) {
	if !s.files.Available(binding.Folder) {
		return "", false, &PausedError{NotebookID: binding.NotebookID}
	}
	prior, known := binding.Files[path]
	if known && prior.Skip {
		return "", false, apperrors.NewApplicationError(mappings.FolderSyncFileSkippedError, nil)
	}
	if known && prior.NoteID != note.ID {
		for _, other := range lib.Notes {
			if other.ID == prior.NoteID && other.DeletedAt == nil {
				return "", false, apperrors.NewApplicationError(mappings.FolderSyncFileTakenError, nil)
			}
		}
	}
	current, exists, err := s.files.ReadNote(binding.Folder, path)
	if err != nil {
		return "", false, apperrors.NewApplicationError(mappings.FolderSyncReadFileError, nil)
	}
	if !exists && known && prior.NoteID == note.ID {
		return "", false, apperrors.NewApplicationError(mappings.FolderSyncFileMissingError, nil)
	}
	written := exists && current == note.Body
	if exists && !written && (!known || prior.Conflict || hash(current) != prior.Hash) {
		return "", false, apperrors.NewApplicationError(mappings.FolderSyncDifferentFileError, nil)
	}
	return current, exists, nil
}

func (s *Service) writeVerifiedLocked(binding Binding, path, body string) error {
	if err := s.files.WriteNote(binding.Folder, path, body); err != nil {
		return apperrors.NewApplicationError(mappings.FolderSyncWriteFileError, nil)
	}
	current, exists, err := s.files.ReadNote(binding.Folder, path)
	if err != nil || !exists || current != body {
		return apperrors.NewApplicationError(mappings.FolderSyncVerifyFileError, nil)
	}
	return nil
}

func (s *Service) recordSyncedLocked(target syncTarget, note *domain.Note) error {
	binding := s.bindings[target.index]
	prior := binding.Files[target.path]
	files := maps.Clone(binding.Files)
	if files == nil {
		files = map[string]FileState{}
	}
	files[target.path] = FileState{NoteID: note.ID, Hash: hash(note.Body)}
	if prior.Conflict && binding.Conflicts > 0 {
		binding.Conflicts--
	}
	binding.Files = files
	s.bindings[target.index] = binding
	s.dirty = true
	if err := s.writeConfig(); err != nil {
		return apperrors.NewApplicationError(mappings.FolderSyncStateSaveError, nil)
	}
	return nil
}
