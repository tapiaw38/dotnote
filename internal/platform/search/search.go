package search

import (
	"dotnote/internal/domain"
)

type Options struct {
	NotebookID *string `json:"notebookId"`
	Search     string  `json:"search"`
	Tag        string  `json:"tag"`
	Status     string  `json:"status"`
	PinnedOnly bool    `json:"pinnedOnly"`
	Order      string  `json:"order"`
}

func VisibleNotes(data *domain.Library, options Options) []domain.Note {
	if data == nil {
		return nil
	}
	order := options.Order
	if order == "" {
		order = "updated-desc"
	}
	bookNames := make(map[string]string, len(data.Notebooks))
	children := make(map[string][]string)
	for _, book := range data.Notebooks {
		bookNames[book.ID] = fold(book.Name)
		parent := ""
		if book.ParentID != nil {
			parent = *book.ParentID
		}
		children[parent] = append(children[parent], book.ID)
	}
	scope := map[string]bool{}
	if options.NotebookID != nil && *options.NotebookID != "" {
		pending := []string{*options.NotebookID}
		for len(pending) > 0 {
			id := pending[len(pending)-1]
			pending = pending[:len(pending)-1]
			if scope[id] {
				continue
			}
			scope[id] = true
			pending = append(pending, children[id]...)
		}
	}
	terms := compile(options.Search)
	tag := options.Tag
	status := options.Status
	result := make([]domain.Note, 0, len(data.Notes))
	for _, note := range data.Notes {
		if note.DeletedAt != nil || options.PinnedOnly && (note.Pinned == nil || !*note.Pinned) {
			continue
		}
		if options.NotebookID != nil && *options.NotebookID != "" && (note.NotebookID == nil || !scope[*note.NotebookID]) {
			continue
		}
		if tag != "" {
			found := false
			for _, value := range note.Tags {
				if value == tag {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		if status != "" && string(note.Status) != status {
			continue
		}
		if !matches(note, terms, bookNames) {
			continue
		}
		result = append(result, note)
	}
	sortNotes(result, order)
	return result
}
