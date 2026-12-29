package engine

import (
	"context"
	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"errors"
	"slices"

	"dotnote/internal/domain"
)

type LinkRequest struct {
	Folder     string
	NotebookID string
	Name       string
}

type LinkPreview struct {
	Folder     string   `json:"folder"`
	Files      int      `json:"files"`
	Subfolders []string `json:"subfolders"`
	Exports    int      `json:"exports"`
}

type LinkResult struct {
	NotebookID string   `json:"notebookId"`
	Created    []string `json:"created"`
	Imported   int      `json:"imported"`
	Conflicts  int      `json:"conflicts"`
}

type LinkCommit func(created []string) (undo func(), err error)

func (s *Service) Protect(home string, private ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.home, s.private = home, private
}

func (s *Service) CheckLink(req LinkRequest) (LinkPreview, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := s.library.GetLibrary(context.Background())
	if err != nil {
		return LinkPreview{}, err
	}
	preview, _, err := s.checkLink(data, req)
	return preview, err
}

func (s *Service) Link(req LinkRequest, commit LinkCommit) (LinkResult, error) {
	s.mu.Lock()
	result, err := s.link(req, commit)
	listener := s.onImport
	s.mu.Unlock()
	if err == nil && listener != nil {
		listener()
	}
	return result, err
}

func (s *Service) link(req LinkRequest, commit LinkCommit) (LinkResult, error) {
	files := s.files
	written := &journal{Files: files}
	s.files = written
	imported, err := s.importLink(req)
	s.files = files
	if err != nil {
		written.undo()
		return LinkResult{}, err
	}
	revert := func(cause error) (LinkResult, error) {
		written.undo()
		if err := libraryRepo.Apply(context.Background(), s.library, func(data *domain.Library) (bool, error) { return true, imported.remove(data) }); err != nil {
			return LinkResult{}, errors.Join(cause, apperrors.NewApplicationError(mappings.FolderSyncImportRevertError, nil))
		}
		return LinkResult{}, cause
	}
	undo, err := commit(imported.result.Created)
	if err != nil {
		return revert(err)
	}
	next := append(slices.Clone(s.bindings), imported.binding)
	if err := files.WriteConfig(next); err != nil {
		undo()
		return revert(apperrors.NewApplicationError(mappings.FolderSyncSaveLinkError, nil))
	}
	s.bindings = next
	s.dirty = false
	return imported.result, nil
}

func (s *Service) LinkedNotebooks() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := []string{}
	for _, binding := range s.bindings {
		ids = append(ids, binding.NotebookID)
	}
	return ids
}
