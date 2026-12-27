package domain

import "errors"

var (
	ErrNotebookIDTaken       = errors.New("notebook ID already exists")
	ErrNotebookParentMissing = errors.New("notebook parent does not exist")
)

type Notebook struct {
	ID       string
	Name     string
	ParentID *string
	Icon     *string
	Order    *float64
}

func (b Notebook) Clone() Notebook {
	return Notebook{
		ID:       b.ID,
		Name:     b.Name,
		ParentID: cloneValue(b.ParentID),
		Icon:     cloneValue(b.Icon),
		Order:    cloneValue(b.Order),
	}
}

func (b Notebook) HasParent(parentID *string) bool {
	return sameOptionalString(b.ParentID, parentID)
}

func (l *Library) AddNotebook(book Notebook) error {
	if l.HasNotebook(book.ID) {
		return ErrNotebookIDTaken
	}
	if book.ParentID != nil && !l.HasNotebook(*book.ParentID) {
		return ErrNotebookParentMissing
	}
	l.Notebooks = append(l.Notebooks, book)
	return nil
}
