package library

import (
	"slices"
	"sort"
	"strings"
	"time"

	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/search"
	"dotnote/internal/platform/utils"

	"github.com/google/uuid"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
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
			*existing = prior
			continue
		}
		lib.Notes = append(lib.Notes, prior)
	}
}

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
