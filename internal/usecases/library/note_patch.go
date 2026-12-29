package library

import (
	"slices"
	"strings"

	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

type (
	NotePatch struct {
		Version    *float64
		Title      *string
		Body       *string
		Tags       []string
		TagsSet    bool
		Status     *string
		NotebookID *string
		MoveSet    bool
	}
)

func uniqueTags(tags []string) []string {
	unique := make([]string, 0, len(tags))
	for _, tag := range tags {
		if !slices.Contains(unique, tag) {
			unique = append(unique, tag)
		}
	}
	return unique
}

func (p NotePatch) validate(lib *domain.Library, note domain.Note) apperrors.ApplicationError {
	switch {
	case p.Version != nil && *p.Version != note.UpdatedAt:
		return apperrors.NewApplicationError(mappings.NoteUpdateConflictError, nil)
	case p.Title != nil && strings.TrimSpace(*p.Title) == "":
		return apperrors.NewApplicationError(mappings.NoteTitleInvalidError, nil)
	case p.Status != nil && !domain.NoteStatus(*p.Status).Valid():
		return apperrors.NewApplicationError(mappings.NoteStatusInvalidError, nil)
	case p.MoveSet:
		return requireNotebook(lib, p.NotebookID)
	}
	return nil
}

func (p NotePatch) apply(note *domain.Note) {
	if p.Title != nil {
		note.Title = strings.TrimSpace(*p.Title)
	}
	if p.Body != nil {
		note.Body = *p.Body
	}
	if p.Status != nil {
		note.Status = domain.NoteStatus(*p.Status)
	}
	if p.TagsSet {
		note.Tags = cleanTags(p.Tags)
	}
	if p.MoveSet {
		note.MoveTo(p.NotebookID)
	}
}

func cleanTags(tags []string) []string {
	cleaned := make([]string, 0, len(tags))
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag != "" && len(tag) <= maxTagLength {
			cleaned = append(cleaned, tag)
		}
	}
	return uniqueTags(cleaned)
}
