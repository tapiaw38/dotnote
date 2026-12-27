package bridge

import (
	"slices"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

const (
	maxBacklinks     = 50
	maxBacklinkLines = 10
)

type (
	BacklinkSource func(noteID string, notebookIDs []string) ([]BacklinkOutputData, error)

	BacklinkLineOutputData struct {
		Line int    `json:"line"`
		Text string `json:"text"`
	}

	BacklinkOutputData struct {
		ID         string                   `json:"id"`
		Title      string                   `json:"title"`
		NotebookID string                   `json:"notebookId"`
		Lines      []BacklinkLineOutputData `json:"lines"`
	}
)

func (s *Service) SetBacklinks(source BacklinkSource) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.backlinks = source
}

func (s *Service) readBacklinks(sessionID string, input map[string]any) (any, error) {
	source, noteID, shared, err := s.prepareBacklinks(sessionID, input)
	if err != nil {
		return nil, err
	}
	found, err := source(noteID, shared)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	client, lib, err := s.sessionLibraryLocked(sessionID)
	if err != nil {
		return nil, err
	}
	if s.sharedNoteLocked(lib, noteID) == nil {
		return nil, apperrors.NewApplicationError(mappings.AgentNoteNotFoundError, nil)
	}
	visible := slices.DeleteFunc(found, func(backlink BacklinkOutputData) bool {
		return s.sharedNoteLocked(lib, backlink.ID) == nil
	})
	hasMore := len(visible) > maxBacklinks
	visible = visible[:min(len(visible), maxBacklinks)]
	for i := range visible {
		visible[i].Lines = visible[i].Lines[:min(len(visible[i].Lines), maxBacklinkLines)]
	}
	s.recordLocked(client.Client.Name, "read", noteID, sessionID)
	return map[string]any{"noteId": noteID, "backlinks": visible, "hasMore": hasMore}, nil
}

func (s *Service) prepareBacklinks(sessionID string, input map[string]any) (BacklinkSource, string, []string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, lib, err := s.sessionLibraryLocked(sessionID)
	if err != nil {
		return nil, "", nil, err
	}
	link, err := noteReference(input)
	if err != nil {
		return nil, "", nil, err
	}
	note := s.sharedNoteLocked(lib, link.ID)
	if note == nil || s.backlinks == nil {
		return nil, "", nil, apperrors.NewApplicationError(mappings.AgentNoteNotFoundError, nil)
	}
	shared := []string{}
	for id, allowed := range s.scope {
		if allowed && lib.HasNotebook(id) {
			shared = append(shared, id)
		}
	}
	slices.Sort(shared)
	return s.backlinks, note.ID, shared, nil
}
