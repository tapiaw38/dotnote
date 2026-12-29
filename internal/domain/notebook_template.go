package domain

import (
	"slices"
	"strings"
)

type (
	NotebookTemplateBook struct {
		Key   string
		Name  string
		Icon  string
		Order *float64
	}

	NotebookTemplateNote struct {
		Book  string
		Title string
		Body  string
		Tags  []string
	}

	NotebookTemplate struct {
		ID          string
		Title       string
		Description string
		Notebook    NotebookTemplateBook
		Children    []NotebookTemplateBook
		Tags        []string
		Notes       []NotebookTemplateNote
	}
)

func (t NotebookTemplate) Clone() NotebookTemplate {
	children := make([]NotebookTemplateBook, len(t.Children))
	for i, child := range t.Children {
		children[i] = NotebookTemplateBook{Key: child.Key, Name: child.Name, Icon: child.Icon, Order: cloneValue(child.Order)}
	}
	notes := make([]NotebookTemplateNote, len(t.Notes))
	for i, note := range t.Notes {
		notes[i] = NotebookTemplateNote{Book: note.Book, Title: note.Title, Body: note.Body, Tags: slices.Clone(note.Tags)}
	}
	return NotebookTemplate{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Notebook:    NotebookTemplateBook{Key: t.Notebook.Key, Name: t.Notebook.Name, Icon: t.Notebook.Icon, Order: cloneValue(t.Notebook.Order)},
		Children:    children,
		Tags:        slices.Clone(t.Tags),
		Notes:       notes,
	}
}

func (t NotebookTemplate) Instantiate(now float64, newID func() string) ([]Notebook, []Note) {
	books, ids := t.notebooks(newID)
	notes := make([]Note, 0, len(t.Notes))
	for _, spec := range t.Notes {
		bookID, ok := ids[spec.Book]
		if !ok {
			bookID = books[0].ID
		}
		tags := append([]string{}, spec.Tags...)
		if len(tags) == 0 {
			tags = append(tags, t.Tags...)
		}
		createdAt := now
		notes = append(notes, Note{
			ID:         newID(),
			NotebookID: &bookID,
			Title:      trimmedOr(spec.Title, "Untitled note"),
			Body:       spec.Body,
			Tags:       tags,
			Status:     NoteStatusActive,
			CreatedAt:  &createdAt,
			UpdatedAt:  now,
		})
	}
	return books, notes
}

func (t NotebookTemplate) notebooks(newID func() string) ([]Notebook, map[string]string) {
	root := notebookFromSpec(t.Notebook, t.Title, nil, newID)
	books := []Notebook{root}
	ids := map[string]string{"": root.ID}
	for i, spec := range t.Children {
		rootID := root.ID
		child := notebookFromSpec(spec, "Notebook", &rootID, newID)
		if child.Order == nil {
			order := float64(i + 1)
			child.Order = &order
		}
		key := spec.Key
		if key == "" {
			key = spec.Name
		}
		ids[key] = child.ID
		books = append(books, child)
	}
	return books, ids
}

func notebookFromSpec(spec NotebookTemplateBook, fallbackName string, parentID *string, newID func() string) Notebook {
	book := Notebook{ID: newID(), Name: trimmedOr(spec.Name, fallbackName), ParentID: parentID, Order: cloneValue(spec.Order)}
	if icon := strings.TrimSpace(spec.Icon); icon != "" {
		book.Icon = &icon
	}
	return book
}

func trimmedOr(value, fallback string) string {
	if trimmed := strings.TrimSpace(value); trimmed != "" {
		return trimmed
	}
	return fallback
}
