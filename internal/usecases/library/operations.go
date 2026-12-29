package library

import (
	"slices"

	"dotnote/internal/domain"
	"dotnote/internal/platform/utils"

	"github.com/google/uuid"
)

func removeNotebookTree(lib *domain.Library, id string, now float64) {
	removed := lib.NotebookSubtree(id)
	lib.Notebooks = slices.DeleteFunc(lib.Notebooks, func(book domain.Notebook) bool { return removed[book.ID] })
	for i := range lib.Notes {
		note := &lib.Notes[i]
		if note.NotebookID == nil || !removed[*note.NotebookID] {
			continue
		}
		note.NotebookID = nil
		if note.DeletedAt == nil {
			note.DeletedAt = utils.Pointer(now)
		}
	}
}

func noteFromDraft(draft domain.TemplateDraft, tags []string, templateID string, now float64) domain.Note {
	if len(draft.Tags) > 0 {
		tags = draft.Tags
	}
	return domain.Note{ID: uuid.NewString(), NotebookID: draft.NotebookID, Title: draft.Title, Body: draft.Body, Tags: append([]string{}, tags...), Status: draft.Status, UpdatedAt: now, CreatedAt: &now, SourceTemplateID: &templateID}
}

func activeTags(lib *domain.Library) []string {
	tags := []string{}
	for _, note := range lib.Notes {
		if !note.Trashed() {
			tags = append(tags, note.Tags...)
		}
	}
	slices.Sort(tags)
	return slices.Compact(tags)
}
