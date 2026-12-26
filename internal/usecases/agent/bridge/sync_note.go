package bridge

import (
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"errors"
	"fmt"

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
	link, _ := noteReference(input)
	id := link.ID
	read, ok := s.readVersionLocked(client, id, input)
	if !ok {
		s.mu.Unlock()
		return nil, apperrors.NewApplicationError(mappings.AgentSyncVersionConflictError, nil)
	}
	note := s.sharedNoteLocked(lib, id)
	if note == nil || !sameSnapshot(read, note) {
		s.mu.Unlock()
		return nil, apperrors.NewApplicationError(mappings.AgentSyncVersionConflictError, nil)
	}
	synchronizer := s.synchronizer
	name := client.Client.Name
	updatedAt := read.UpdatedAt
	authorize := func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		current, err := s.library.Load()
		if err != nil || !s.enabledLocked() || s.sessions[sessionID] == nil {
			return false
		}
		return sameSnapshot(read, s.sharedNoteLocked(current, id))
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
