package libraryio

import (
	"strconv"
	"strings"

	"dotnote/internal/adapters/datasources/markdownio"
	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/utils"

	"github.com/google/uuid"
)

const fallbackNotebookName = "Imported notes"

type folderImport struct {
	data    *domain.Library
	used    map[string]bool
	parents map[string]*string
	books   []domain.Notebook
	notes   []domain.Note
}

func requireDestination(data *domain.Library, notebookID *string) apperrors.ApplicationError {
	if notebookID != nil && !data.HasNotebook(*notebookID) {
		return apperrors.NewApplicationError(mappings.ImportNotebookNotFoundError, nil)
	}
	return nil
}

func importedNote(id string, notebookID *string, file markdownio.ImportFile) domain.Note {
	at := file.UpdatedAt
	return domain.Note{ID: id, NotebookID: notebookID, Title: file.Title, Body: file.Body, CreatedAt: &at, UpdatedAt: at, Tags: []string{}, Status: domain.NoteStatusActive}
}

func newFolderImport(data *domain.Library, root *string) *folderImport {
	used := map[string]bool{}
	for _, book := range data.Notebooks {
		used[book.ID] = true
	}
	for _, note := range data.Notes {
		used[note.ID] = true
	}
	return &folderImport{data: data, used: used, parents: map[string]*string{"": root}}
}

func (f *folderImport) takeID() (string, apperrors.ApplicationError) {
	id := uuid.NewString()
	if f.used[id] {
		return "", apperrors.NewApplicationError(mappings.ImportDuplicateError, nil)
	}
	f.used[id] = true
	return id, nil
}

func (f *folderImport) freeRootName(base string, parentID *string) string {
	if base == "" {
		base = fallbackNotebookName
	}
	taken := map[string]bool{}
	for _, book := range f.data.Notebooks {
		if utils.SameValue(book.ParentID, parentID) {
			taken[strings.ToLower(book.Name)] = true
		}
	}
	name := base
	for suffix := 2; taken[strings.ToLower(name)]; suffix++ {
		name = base + " (" + strconv.Itoa(suffix) + ")"
	}
	return name
}

func (f *folderImport) addRoot(name string, parentID *string) apperrors.ApplicationError {
	id, err := f.takeID()
	if err != nil {
		return err
	}
	f.books = append(f.books, domain.Notebook{ID: id, Name: f.freeRootName(name, parentID), ParentID: parentID})
	f.parents[""] = &id
	return nil
}

func (f *folderImport) sectionNotebook(sections []string) (*string, apperrors.ApplicationError) {
	parent, prefix := f.parents[""], ""
	for _, section := range sections {
		prefix += "/" + section
		if _, known := f.parents[prefix]; !known {
			id, err := f.takeID()
			if err != nil {
				return nil, err
			}
			f.books = append(f.books, domain.Notebook{ID: id, Name: section, ParentID: parent})
			f.parents[prefix] = &id
		}
		parent = f.parents[prefix]
	}
	return parent, nil
}

func (f *folderImport) addFile(file markdownio.ImportFile) apperrors.ApplicationError {
	parent, err := f.sectionNotebook(file.Sections)
	if err != nil {
		return err
	}
	id, err := f.takeID()
	if err != nil {
		return err
	}
	f.notes = append(f.notes, importedNote(id, parent, file))
	return nil
}

func importFolder(data *domain.Library, scanned markdownio.ImportScan, notebookID *string, createNotebook bool) (int, apperrors.ApplicationError) {
	if err := requireDestination(data, notebookID); err != nil {
		return 0, err
	}
	pending := newFolderImport(data, notebookID)
	if createNotebook {
		if err := pending.addRoot(scanned.Name, notebookID); err != nil {
			return 0, err
		}
	}
	for _, file := range scanned.Files {
		if err := pending.addFile(file); err != nil {
			return 0, err
		}
	}
	data.Notebooks = append(data.Notebooks, pending.books...)
	data.Notes = append(data.Notes, pending.notes...)
	return len(pending.notes), nil
}
