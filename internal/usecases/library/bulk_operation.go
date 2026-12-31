package library

import (
	"slices"
	"strings"
	"time"

	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/utils"
)

const (
	bulkMove      = "move"
	bulkAddTag    = "addTag"
	bulkRemoveTag = "removeTag"
	bulkStatus    = "status"
	bulkPin       = "pin"
	bulkUnpin     = "unpin"
	bulkTrash     = "trash"

	maxBulkNotes = 1000
	maxTagLength = 64
)

type (
	BulkOperation struct {
		Kind       string
		NotebookID *string
		Tag        string
		Status     string
	}
)

func (o BulkOperation) normalized(ids []string) (BulkOperation, apperrors.ApplicationError) {
	if len(ids) == 0 || len(ids) > maxBulkNotes {
		return o, apperrors.NewApplicationError(mappings.NoteSelectionInvalidError, nil)
	}
	switch o.Kind {
	case bulkStatus:
		if !domain.NoteStatus(o.Status).Valid() {
			return o, apperrors.NewApplicationError(mappings.NoteStatusInvalidError, nil)
		}
	case bulkAddTag, bulkRemoveTag:
		o.Tag = strings.TrimSpace(o.Tag)
		if o.Tag == "" || len(o.Tag) > maxTagLength {
			return o, apperrors.NewApplicationError(mappings.NoteTagInvalidError, nil)
		}
	case bulkMove, bulkPin, bulkUnpin, bulkTrash:
	default:
		return o, apperrors.NewApplicationError(mappings.NoteBulkActionInvalidError, nil)
	}
	return o, nil
}

func (o BulkOperation) apply(lib *domain.Library, ids []string, now time.Time) ([]domain.Note, apperrors.ApplicationError) {
	if o.Kind == bulkMove {
		if err := requireNotebook(lib, o.NotebookID); err != nil {
			return nil, err
		}
	}
	selected := make(map[string]bool, len(ids))
	for _, id := range ids {
		selected[id] = true
	}
	var previous []domain.Note
	for i := range lib.Notes {
		note := &lib.Notes[i]
		if !selected[note.ID] {
			continue
		}
		previous = append(previous, note.Clone())
		lib.RecordEdit(note.ID, now)
		o.applyTo(note, millis(now))
	}
	if len(previous) == 0 {
		return nil, apperrors.NewApplicationError(mappings.NoteGetNotFoundError, nil)
	}
	return previous, nil
}

func (o BulkOperation) applyTo(note *domain.Note, now float64) {
	switch o.Kind {
	case bulkMove:
		note.MoveTo(o.NotebookID)
	case bulkAddTag:
		if !slices.Contains(note.Tags, o.Tag) {
			note.Tags = append(append([]string{}, note.Tags...), o.Tag)
		}
	case bulkRemoveTag:
		note.Tags = slices.DeleteFunc(append([]string{}, note.Tags...), func(tag string) bool { return tag == o.Tag })
	case bulkStatus:
		note.Status = domain.NoteStatus(o.Status)
	case bulkPin:
		note.Pinned = utils.Pointer(true)
	case bulkUnpin:
		note.Pinned = nil
	case bulkTrash:
		if note.DeletedAt == nil {
			note.DeletedAt = utils.Pointer(now)
		}
	}
}

func restoreNotes(lib *domain.Library, previous []NoteFields) {
	for _, fields := range previous {
		prior := fields.toDomain()
		if existing := lib.NoteByID(prior.ID); existing != nil {
			if prior.Origin == nil {
				prior.Origin = existing.Origin
			}
			*existing = prior
			continue
		}
		lib.Notes = append(lib.Notes, prior)
	}
}
