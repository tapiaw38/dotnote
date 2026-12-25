package bridge

import (
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"errors"
	"fmt"

	"dotnote/internal/domain"
	"dotnote/internal/usecases/foldersync/engine"
)

func (s *Service) syncNote(sessionID string, input map[string]any) (any, error) {
	s.mu.Lock()
	if !s.enabledLocked() {
		s.mu.Unlock()
		return nil, apperrors.NewApplicationError(mappings.AgentAccessForbiddenError, nil)
	}
	client := s.sessions[sessionID]
	if client == nil || client.Client.Name == "" {
		s.mu.Unlock()
		return nil, apperrors.NewApplicationError(mappings.AgentSessionInvalidError, nil)
	}
	if s.synchronizer == nil {
		s.mu.Unlock()
		return nil, apperrors.NewApplicationError(mappings.AgentFolderSyncInternalError, nil)
	}
	lib, err := s.library.Load()
	if err != nil {
		s.mu.Unlock()
		return nil, err
	}
	ref, _ := input["noteId"].(string)
	id := resolveNoteID(ref)
	versionID, _ := input["version"].(string)
	entry, ok := client.Versions[id]
	if !ok || entry.ID != versionID || s.now().After(entry.Expires) {
		s.mu.Unlock()
		return nil, apperrors.NewApplicationError(mappings.AgentSyncVersionConflictError, nil)
	}
	var note *domain.Note
	for i := range lib.Notes {
		if lib.Notes[i].ID == id && lib.Notes[i].DeletedAt == nil && lib.Notes[i].NotebookID != nil && s.scope[*lib.Notes[i].NotebookID] {
			note = &lib.Notes[i]
			break
		}
	}
	if note == nil || !sameSnapshot(entry.Snapshot, note) {
		s.mu.Unlock()
		return nil, apperrors.NewApplicationError(mappings.AgentSyncVersionConflictError, nil)
	}
	synchronizer := s.synchronizer
	name := client.Client.Name
	updatedAt := entry.Snapshot.UpdatedAt
	authorize := func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		current, err := s.library.Load()
		if err != nil || !s.enabledLocked() || s.sessions[sessionID] == nil {
			return false
		}
		for i := range current.Notes {
			candidate := &current.Notes[i]
			if candidate.ID == id && candidate.DeletedAt == nil && candidate.NotebookID != nil && s.scope[*candidate.NotebookID] {
				return sameSnapshot(entry.Snapshot, candidate)
			}
		}
		return false
	}
	s.mu.Unlock()
	path, err := synchronizer.SyncNote(id, updatedAt, authorize)
	var paused *engine.PausedError
	if errors.As(err, &paused) {
		s.mu.Lock()
		shared := s.scope[paused.NotebookID]
		s.mu.Unlock()
		if !shared {
			return nil, apperrors.NewApplicationError(mappings.AgentSyncPausedLockedError, nil)
		}
		return nil, apperrors.NewApplicationError(mappings.AgentSyncRelinkLockedError, nil).WithMessage(fmt.Sprintf("The linked folder is missing, so the link is paused. Use propose_link_folder with notebookId %q and the folder's new location.", paused.NotebookID))
	}
	if errors.Is(err, engine.ErrNoBinding) {
		return nil, apperrors.NewApplicationError(mappings.AgentSyncBindingNotFoundError, nil)
	}
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.recordLocked(name, "synchronized", id, sessionID)
	s.mu.Unlock()
	return map[string]any{"id": id, "status": "synchronized", "relativePath": path}, nil
}
