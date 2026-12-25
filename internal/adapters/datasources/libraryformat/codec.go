package libraryformat

import (
	"encoding/json"
	"maps"
	"slices"

	"dotnote/internal/domain"
	"dotnote/internal/platform/utils"
)

type (
	DayActivityJSON struct {
		Created int `json:"created"`
		Edited  int `json:"edited"`
	}

	PublishedJSON struct {
		GistID    string  `json:"gistId"`
		URL       string  `json:"url"`
		UpdatedAt float64 `json:"updatedAt"`
	}

	NotebookJSON struct {
		ID       string   `json:"id"`
		Name     string   `json:"name"`
		ParentID *string  `json:"parentId"`
		Icon     *string  `json:"icon,omitempty"`
		Order    *float64 `json:"order,omitempty"`
	}

	RevisionJSON struct {
		Title     string  `json:"title"`
		Body      string  `json:"body"`
		UpdatedAt float64 `json:"updatedAt"`
		SavedAt   float64 `json:"savedAt"`
	}

	NoteJSON struct {
		ID               string         `json:"id"`
		NotebookID       *string        `json:"notebookId"`
		Title            string         `json:"title"`
		Body             string         `json:"body"`
		Tags             []string       `json:"tags"`
		Status           string         `json:"status"`
		UpdatedAt        float64        `json:"updatedAt"`
		Pinned           *bool          `json:"pinned,omitempty"`
		SourceTemplateID *string        `json:"sourceTemplateId,omitempty"`
		CreatedAt        *float64       `json:"createdAt,omitempty"`
		DeletedAt        *float64       `json:"deletedAt,omitempty"`
		AgentUnread      *bool          `json:"agentUnread,omitempty"`
		Published        *PublishedJSON `json:"published,omitempty"`
		Order            *float64       `json:"order,omitempty"`
		Revisions        []RevisionJSON `json:"revisions,omitempty"`
		ConflictCopy     bool           `json:"conflictCopy,omitempty"`
	}

	TemplateJSON struct {
		ID                string         `json:"id"`
		Title             string         `json:"title"`
		Body              string         `json:"body"`
		Category          string         `json:"category,omitempty"`
		Status            string         `json:"status,omitempty"`
		Meta              map[string]any `json:"meta,omitempty"`
		AgentInstructions string         `json:"agentInstructions,omitempty"`
	}

	libraryEncoded struct {
		Notebooks   []NotebookJSON             `json:"notebooks"`
		Notes       []NoteJSON                 `json:"notes"`
		Templates   *[]TemplateJSON            `json:"templates,omitempty"`
		Activity    map[string]DayActivityJSON `json:"activity,omitempty"`
		ActivityDay string                     `json:"activityDay,omitempty"`
		ActivityIDs []string                   `json:"activityIds,omitempty"`
	}

	libraryDecoded struct {
		Notebooks   []NotebookJSON             `json:"notebooks"`
		Notes       []NoteJSON                 `json:"notes"`
		Templates   []TemplateJSON             `json:"templates,omitempty"`
		Activity    map[string]DayActivityJSON `json:"activity,omitempty"`
		ActivityDay string                     `json:"activityDay,omitempty"`
		ActivityIDs []string                   `json:"activityIds,omitempty"`
	}
)

func ToNotebookJSON(book domain.Notebook) NotebookJSON {
	return NotebookJSON{
		ID:       book.ID,
		Name:     book.Name,
		ParentID: utils.ClonePointer(book.ParentID),
		Icon:     utils.ClonePointer(book.Icon),
		Order:    utils.ClonePointer(book.Order),
	}
}

func FromNotebookJSON(book NotebookJSON) domain.Notebook {
	return domain.Notebook{
		ID:       book.ID,
		Name:     book.Name,
		ParentID: utils.ClonePointer(book.ParentID),
		Icon:     utils.ClonePointer(book.Icon),
		Order:    utils.ClonePointer(book.Order),
	}
}

func ToPublishedJSON(published *domain.Published) *PublishedJSON {
	if published == nil {
		return nil
	}
	return &PublishedJSON{GistID: published.GistID, URL: published.URL, UpdatedAt: published.UpdatedAt}
}

func FromPublishedJSON(published *PublishedJSON) *domain.Published {
	if published == nil {
		return nil
	}
	return &domain.Published{GistID: published.GistID, URL: published.URL, UpdatedAt: published.UpdatedAt}
}

func ToNoteJSON(note domain.Note) NoteJSON {
	var revisions []RevisionJSON
	if note.Revisions != nil {
		revisions = make([]RevisionJSON, len(note.Revisions))
		for i, rev := range note.Revisions {
			revisions[i] = RevisionJSON{Title: rev.Title, Body: rev.Body, UpdatedAt: rev.UpdatedAt, SavedAt: rev.SavedAt}
		}
	}
	var tags []string
	if note.Tags != nil {
		tags = slices.Clone(note.Tags)
	}
	return NoteJSON{
		ID:               note.ID,
		NotebookID:       utils.ClonePointer(note.NotebookID),
		Title:            note.Title,
		Body:             note.Body,
		Tags:             tags,
		Status:           string(note.Status),
		UpdatedAt:        note.UpdatedAt,
		Pinned:           utils.ClonePointer(note.Pinned),
		SourceTemplateID: utils.ClonePointer(note.SourceTemplateID),
		CreatedAt:        utils.ClonePointer(note.CreatedAt),
		DeletedAt:        utils.ClonePointer(note.DeletedAt),
		AgentUnread:      utils.ClonePointer(note.AgentUnread),
		Published:        ToPublishedJSON(note.Published),
		Order:            utils.ClonePointer(note.Order),
		Revisions:        revisions,
		ConflictCopy:     note.ConflictCopy,
	}
}

func FromNoteJSON(note NoteJSON) domain.Note {
	var revisions []domain.Revision
	if note.Revisions != nil {
		revisions = make([]domain.Revision, len(note.Revisions))
		for i, rev := range note.Revisions {
			revisions[i] = domain.Revision{Title: rev.Title, Body: rev.Body, UpdatedAt: rev.UpdatedAt, SavedAt: rev.SavedAt}
		}
	}
	var tags []string
	if note.Tags != nil {
		tags = slices.Clone(note.Tags)
	}
	return domain.Note{
		ID:               note.ID,
		NotebookID:       utils.ClonePointer(note.NotebookID),
		Title:            note.Title,
		Body:             note.Body,
		Tags:             tags,
		Status:           domain.NoteStatus(note.Status),
		UpdatedAt:        note.UpdatedAt,
		Pinned:           utils.ClonePointer(note.Pinned),
		SourceTemplateID: utils.ClonePointer(note.SourceTemplateID),
		CreatedAt:        utils.ClonePointer(note.CreatedAt),
		DeletedAt:        utils.ClonePointer(note.DeletedAt),
		AgentUnread:      utils.ClonePointer(note.AgentUnread),
		Published:        FromPublishedJSON(note.Published),
		Order:            utils.ClonePointer(note.Order),
		Revisions:        revisions,
		ConflictCopy:     note.ConflictCopy,
	}
}

func ToTemplateJSON(tmpl domain.Template) TemplateJSON {
	return TemplateJSON{
		ID:                tmpl.ID,
		Title:             tmpl.Title,
		Body:              tmpl.Body,
		Category:          tmpl.Category,
		Status:            tmpl.Status,
		Meta:              maps.Clone(tmpl.Meta),
		AgentInstructions: tmpl.AgentInstructions,
	}
}

func FromTemplateJSON(tmpl TemplateJSON) domain.Template {
	return domain.Template{
		ID:                tmpl.ID,
		Title:             tmpl.Title,
		Body:              tmpl.Body,
		Category:          tmpl.Category,
		Status:            tmpl.Status,
		Meta:              maps.Clone(tmpl.Meta),
		AgentInstructions: tmpl.AgentInstructions,
	}
}

func MarshalNotebook(book domain.Notebook) ([]byte, error) {
	return json.Marshal(ToNotebookJSON(book))
}

func UnmarshalNotebook(data []byte, target *domain.Notebook) error {
	var raw NotebookJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*target = FromNotebookJSON(raw)
	return nil
}

func MarshalNote(note domain.Note) ([]byte, error) {
	return json.Marshal(ToNoteJSON(note))
}

func UnmarshalNote(data []byte, target *domain.Note) error {
	var raw NoteJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*target = FromNoteJSON(raw)
	return nil
}

func MarshalTemplate(tmpl domain.Template) ([]byte, error) {
	return json.Marshal(ToTemplateJSON(tmpl))
}

func UnmarshalTemplate(data []byte, target *domain.Template) error {
	var raw TemplateJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*target = FromTemplateJSON(raw)
	return nil
}

func MarshalPublished(published *domain.Published) ([]byte, error) {
	return json.Marshal(ToPublishedJSON(published))
}

func MarshalLibrary(lib *domain.Library) ([]byte, error) {
	if lib == nil {
		return []byte("null"), nil
	}
	var notebooks []NotebookJSON
	if lib.Notebooks != nil {
		notebooks = make([]NotebookJSON, len(lib.Notebooks))
		for i, book := range lib.Notebooks {
			notebooks[i] = ToNotebookJSON(book)
		}
	}
	var notes []NoteJSON
	if lib.Notes != nil {
		notes = make([]NoteJSON, len(lib.Notes))
		for i, note := range lib.Notes {
			notes[i] = ToNoteJSON(note)
		}
	}
	payload := libraryEncoded{Notebooks: notebooks, Notes: notes}
	if lib.Templates != nil {
		templates := make([]TemplateJSON, len(lib.Templates))
		for i, tmpl := range lib.Templates {
			templates[i] = ToTemplateJSON(tmpl)
		}
		payload.Templates = &templates
	}
	if len(lib.Activity) > 0 {
		payload.Activity = make(map[string]DayActivityJSON, len(lib.Activity))
		for day, act := range lib.Activity {
			payload.Activity[day] = DayActivityJSON{Created: act.Created, Edited: act.Edited}
		}
	}
	if lib.ActivityDay != "" {
		payload.ActivityDay = lib.ActivityDay
	}
	if len(lib.ActivityIDs) > 0 {
		payload.ActivityIDs = slices.Clone(lib.ActivityIDs)
	}
	return json.Marshal(payload)
}

func UnmarshalLibrary(data []byte, target *domain.Library) error {
	var raw libraryDecoded
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	var notebooks []domain.Notebook
	if raw.Notebooks != nil {
		notebooks = make([]domain.Notebook, len(raw.Notebooks))
		for i, book := range raw.Notebooks {
			notebooks[i] = FromNotebookJSON(book)
		}
	}
	var notes []domain.Note
	if raw.Notes != nil {
		notes = make([]domain.Note, len(raw.Notes))
		for i, note := range raw.Notes {
			notes[i] = FromNoteJSON(note)
		}
	}
	var templates []domain.Template
	if raw.Templates != nil {
		templates = make([]domain.Template, len(raw.Templates))
		for i, tmpl := range raw.Templates {
			templates[i] = FromTemplateJSON(tmpl)
		}
	}
	var activity map[string]domain.DayActivity
	if raw.Activity != nil {
		activity = make(map[string]domain.DayActivity, len(raw.Activity))
		for day, act := range raw.Activity {
			activity[day] = domain.DayActivity{Created: act.Created, Edited: act.Edited}
		}
	}
	*target = domain.Library{
		Notebooks:   notebooks,
		Notes:       notes,
		Templates:   templates,
		Activity:    activity,
		ActivityDay: raw.ActivityDay,
		ActivityIDs: slices.Clone(raw.ActivityIDs),
	}
	return nil
}
