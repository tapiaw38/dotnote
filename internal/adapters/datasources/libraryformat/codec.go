package libraryformat

import (
	"encoding/json"
	"slices"

	"dotnote/internal/domain"
	"dotnote/internal/platform/utils"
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
