package engine

import (
	"context"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"maps"
	"slices"

	"dotnote/internal/domain"
)

var errNotMissing = apperrors.NewApplicationError(mappings.FolderSyncNotMissingError, nil)

func (s *Service) missingFile(notebookID, noteID string) (int, string, error) {
	for i, b := range s.bindings {
		if b.NotebookID != notebookID {
			continue
		}
		for _, p := range slices.Sorted(maps.Keys(b.Files)) {
			if state := b.Files[p]; state.NoteID == noteID && state.Missing {
				return i, p, nil
			}
		}
	}
	return 0, "", errNotMissing
}

func (s *Service) RecreateFile(notebookID, noteID string) ([]Binding, error) {
	s.mu.Lock()
	defer s.notifyState(s.states())
	defer s.mu.Unlock()
	index, path, err := s.missingFile(notebookID, noteID)
	if err != nil {
		return nil, err
	}
	binding := s.bindings[index]
	if !s.files.Available(binding.Folder) {
		return nil, &PausedError{NotebookID: notebookID}
	}
	lib, err := s.library.GetLibrary(context.Background())
	if err != nil {
		return nil, err
	}
	at := slices.IndexFunc(lib.Notes, func(n domain.Note) bool { return n.ID == noteID && n.DeletedAt == nil })
	if at < 0 {
		return nil, apperrors.NewApplicationError(mappings.FolderSyncNoteNotFoundError, nil)
	}
	if _, exists, err := s.files.ReadNote(binding.Folder, path); err != nil {
		return nil, err
	} else if exists {
		return nil, apperrors.NewApplicationError(mappings.FolderSyncFileReturnedError, nil)
	}
	body := lib.Notes[at].Body
	if err := s.files.WriteNote(binding.Folder, path, body); err != nil {
		return nil, err
	}
	return s.setFiles(index, map[string]FileState{path: {NoteID: noteID, Hash: hash(body)}})
}

func (s *Service) SkipNote(notebookID, noteID string) ([]Binding, error) {
	s.mu.Lock()
	defer s.notifyState(s.states())
	defer s.mu.Unlock()
	index, _, err := s.missingFile(notebookID, noteID)
	if err != nil {
		return nil, err
	}
	changed := map[string]FileState{}
	for p, state := range s.bindings[index].Files {
		if state.NoteID == noteID {
			state.Missing, state.Skip = false, true
			changed[p] = state
		}
	}
	return s.setFiles(index, changed)
}

func (s *Service) setFiles(index int, states map[string]FileState) ([]Binding, error) {
	next := slices.Clone(s.bindings)
	next[index].Files = maps.Clone(next[index].Files)
	maps.Copy(next[index].Files, states)
	if err := s.files.WriteConfig(next); err != nil {
		return nil, err
	}
	s.bindings, s.dirty = next, false
	return s.status(), nil
}
