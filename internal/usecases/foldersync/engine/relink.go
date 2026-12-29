package engine

import (
	"context"
	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"errors"
	"path/filepath"
	"slices"

	"dotnote/internal/domain"
)

type RelinkRequest struct {
	NotebookID string
	Folder     string
	Restricted bool
}

type RelinkPreview struct {
	Previous   string   `json:"previous"`
	Folder     string   `json:"folder"`
	Known      int      `json:"known"`
	Matched    int      `json:"matched"`
	Created    int      `json:"created"`
	Updated    int      `json:"updated"`
	Edited     int      `json:"edited"`
	Imported   int      `json:"imported"`
	Conflicts  int      `json:"conflicts"`
	Subfolders []string `json:"subfolders"`
}

func (s *Service) Binding(notebookID string) (Binding, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, b := range s.status() {
		if b.NotebookID == notebookID {
			return b, true
		}
	}
	return Binding{}, false
}

func (s *Service) Available(folder string) bool { return s.files.Available(folder) }

func (s *Service) checkRelink(data *domain.Library, req RelinkRequest) (int, string, error) {
	index := slices.IndexFunc(s.bindings, func(b Binding) bool { return b.NotebookID == req.NotebookID })
	if index < 0 || !data.HasNotebook(req.NotebookID) {
		return 0, "", apperrors.NewApplicationError(mappings.FolderSyncNotLinkedError, nil)
	}
	if req.Restricted {
		if s.files.Available(s.bindings[index].Folder) {
			return 0, "", apperrors.NewApplicationError(mappings.FolderSyncLinkAvailableError, nil)
		}
		folder, err := s.linkable(req.Folder, req.NotebookID)
		return index, folder, err
	}
	if !filepath.IsAbs(req.Folder) {
		return 0, "", apperrors.NewApplicationError(mappings.FolderSyncFolderInvalidError, nil)
	}
	folder, err := s.files.Resolve(req.Folder)
	if err != nil || !s.files.Available(folder) {
		return 0, "", apperrors.NewApplicationError(mappings.FolderSyncFolderNotFoundError, nil)
	}
	for _, other := range s.bindings {
		if other.NotebookID == req.NotebookID {
			continue
		}
		if path := s.resolved(other.Folder); within(folder, path) || within(path, folder) {
			return 0, "", apperrors.NewApplicationError(mappings.FolderSyncOverlapNotebookError, nil)
		}
	}
	return index, folder, nil
}

func (s *Service) CheckRelink(req RelinkRequest) (RelinkPreview, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := s.library.GetLibrary(context.Background())
	if err != nil {
		return RelinkPreview{}, err
	}
	copied := data.Clone()
	files := s.files
	log := &journal{Files: files, dry: true}
	s.files = log
	defer func() { s.files = files }()
	result, err := s.apply(copied, req, log)
	return result.preview, err
}

func (s *Service) Relink(req RelinkRequest, commit LinkCommit) (LinkResult, error) {
	s.mu.Lock()
	result, err := s.relink(req, commit)
	onImport, onState := s.onImport, s.onState
	s.mu.Unlock()
	if err == nil {
		if onImport != nil {
			onImport()
		}
		if onState != nil {
			onState()
		}
	}
	return result, err
}

func (s *Service) relink(req RelinkRequest, commit LinkCommit) (LinkResult, error) {
	files := s.files
	log := &journal{Files: files}
	var change relinked
	s.files = log
	err := libraryRepo.Apply(context.Background(), s.library, func(data *domain.Library) (bool, error) {
		var err error
		change, err = s.apply(data, req, log)
		if err != nil {
			return false, err
		}
		return len(change.notes)+len(change.edited)+len(change.books) > 0, nil
	})
	s.files = files
	if err != nil {
		log.undo()
		return LinkResult{}, err
	}
	revert := func(cause error) (LinkResult, error) {
		log.undo()
		if err := libraryRepo.Apply(context.Background(), s.library, func(data *domain.Library) (bool, error) { return true, change.remove(data) }); err != nil {
			return LinkResult{}, errors.Join(cause, apperrors.NewApplicationError(mappings.FolderSyncRestoreError, nil))
		}
		return LinkResult{}, cause
	}
	undo := func() {}
	if commit != nil {
		if undo, err = commit(change.books); err != nil {
			return revert(err)
		}
	}
	next := slices.Clone(s.bindings)
	index := slices.IndexFunc(next, func(b Binding) bool { return b.NotebookID == req.NotebookID })
	next[index] = change.binding
	if err := files.WriteConfig(next); err != nil {
		undo()
		return revert(apperrors.NewApplicationError(mappings.FolderSyncSaveLinkError, nil))
	}
	s.bindings = next
	s.dirty = false
	delete(s.missed, req.NotebookID)
	return LinkResult{NotebookID: req.NotebookID, Created: change.books, Imported: len(change.notes), Conflicts: change.binding.Conflicts}, nil
}
