package engine

import (
	"context"
	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"slices"

	"dotnote/internal/domain"

	"github.com/google/uuid"
)

type importedLink struct {
	binding Binding
	result  LinkResult
	notes   map[string]bool
}

func (i importedLink) remove(data *domain.Library) error {
	data.Notes = slices.DeleteFunc(data.Notes, func(n domain.Note) bool { return i.notes[n.ID] })
	data.Notebooks = slices.DeleteFunc(data.Notebooks, func(b domain.Notebook) bool { return slices.Contains(i.result.Created, b.ID) })
	return nil
}

func (s *Service) importLink(req LinkRequest) (importedLink, error) {
	var imported importedLink
	err := libraryRepo.Apply(context.Background(), s.library, func(data *domain.Library) (bool, error) {
		preview, scan, err := s.checkLink(data, req)
		if err != nil {
			return false, err
		}
		if preview.Folder != req.Folder {
			return false, apperrors.NewApplicationError(mappings.FolderSyncFolderChangedError, nil)
		}
		books, notes := map[string]bool{}, map[string]bool{}
		for _, book := range data.Notebooks {
			books[book.ID] = true
		}
		for _, note := range data.Notes {
			notes[note.ID] = true
		}
		target := req.NotebookID
		if req.Name != "" {
			target = uuid.NewString()
			parent := req.NotebookID
			data.Notebooks = append(data.Notebooks, domain.Notebook{ID: target, Name: req.Name, ParentID: &parent})
		}
		binding := Binding{NotebookID: target, Folder: preview.Folder, Files: map[string]FileState{}, State: StateActive}
		if _, err := s.reconcile(&binding, data, scan, false); err != nil {
			return false, apperrors.NewApplicationError(mappings.FolderSyncInitialError, nil)
		}
		imported = importedLink{binding: binding, notes: map[string]bool{}, result: LinkResult{NotebookID: target, Created: []string{}, Conflicts: binding.Conflicts}}
		for _, book := range data.Notebooks {
			if !books[book.ID] {
				imported.result.Created = append(imported.result.Created, book.ID)
			}
		}
		for _, note := range data.Notes {
			if !notes[note.ID] {
				imported.notes[note.ID] = true
			}
		}
		imported.result.Imported = len(imported.notes)
		return true, nil
	})
	return imported, err
}
