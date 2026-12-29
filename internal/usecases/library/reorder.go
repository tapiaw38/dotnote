package library

import (
	"slices"
	"sort"

	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/search"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

func reorderNotes(lib *domain.Library, ids []string) apperrors.ApplicationError {
	index := make(map[string]int, len(lib.Notes))
	all := make([]int, len(lib.Notes))
	for i := range lib.Notes {
		index[lib.Notes[i].ID] = i
		all[i] = i
	}
	moving := make(map[int]bool, len(ids))
	for _, id := range ids {
		i, ok := index[id]
		if !ok {
			return apperrors.NewApplicationError(mappings.NoteGetNotFoundError, nil)
		}
		if moving[i] {
			return apperrors.NewApplicationError(mappings.NoteOrderInvalidError, nil)
		}
		moving[i] = true
	}
	sort.SliceStable(all, func(i, j int) bool {
		return search.CompareManual(lib.Notes[all[i]], lib.Notes[all[j]]) < 0
	})
	next := 0
	for slot, i := range all {
		if moving[i] {
			i = index[ids[next]]
			next++
		}
		order := float64(slot - len(all))
		if current := lib.Notes[i].Order; current == nil || *current != order {
			lib.Notes[i].Order = &order
		}
	}
	return nil
}

func requireParent(lib *domain.Library, id string, parentID *string) apperrors.ApplicationError {
	if parentID == nil {
		return nil
	}
	if !lib.HasNotebook(*parentID) {
		return apperrors.NewApplicationError(mappings.NotebookParentNotFoundError, nil)
	}
	if lib.NotebookSubtree(id)[*parentID] {
		return apperrors.NewApplicationError(mappings.NotebookMoveInvalidError, nil)
	}
	return nil
}

func sortedSiblings(lib *domain.Library, id string, parentID *string) []domain.Notebook {
	siblings := make([]domain.Notebook, 0)
	for _, book := range lib.Notebooks {
		if book.ID != id && book.HasParent(parentID) {
			siblings = append(siblings, book)
		}
	}
	names := collate.New(language.Und)
	sort.SliceStable(siblings, func(i, j int) bool {
		a, b := siblings[i], siblings[j]
		if a.Order != nil && b.Order != nil && *a.Order != *b.Order {
			return *a.Order < *b.Order
		}
		if (a.Order == nil) != (b.Order == nil) {
			return a.Order != nil
		}
		return names.CompareString(a.Name, b.Name) < 0
	})
	return siblings
}

func insertionIndex(siblings []domain.Notebook, beforeID, afterID *string) (int, apperrors.ApplicationError) {
	target, offset := beforeID, 0
	if target == nil {
		target, offset = afterID, 1
	}
	if target == nil {
		return len(siblings), nil
	}
	at := slices.IndexFunc(siblings, func(book domain.Notebook) bool { return book.ID == *target })
	if at < 0 {
		return 0, apperrors.NewApplicationError(mappings.NotebookTargetNotFoundError, nil)
	}
	return at + offset, nil
}

func reorderNotebook(lib *domain.Library, input ReorderNotebookInput) (float64, apperrors.ApplicationError) {
	book, err := findNotebook(lib, input.NotebookID)
	if err != nil {
		return 0, err
	}
	if err := requireParent(lib, input.NotebookID, input.ParentID); err != nil {
		return 0, err
	}
	siblings := sortedSiblings(lib, input.NotebookID, input.ParentID)
	at, err := insertionIndex(siblings, input.BeforeID, input.AfterID)
	if err != nil {
		return 0, err
	}
	book.ParentID = input.ParentID
	siblings = slices.Insert(siblings, at, *book)
	position := make(map[string]float64, len(siblings))
	for i, sibling := range siblings {
		position[sibling.ID] = float64(i + 1)
	}
	for i := range lib.Notebooks {
		if order, ok := position[lib.Notebooks[i].ID]; ok {
			lib.Notebooks[i].Order = &order
		}
	}
	return position[input.NotebookID], nil
}
