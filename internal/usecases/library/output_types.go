package library

import (
	"dotnote/internal/adapters/markdown"
	"dotnote/internal/domain"
	"dotnote/internal/platform/search"
)

type (
	SearchTermOutputData struct {
		Field string `json:"field"`
		Value string `json:"value"`
	}

	BacklinkLineOutputData struct {
		Line int    `json:"line"`
		Text string `json:"text"`
	}

	BacklinkOutputData struct {
		NoteID     string                   `json:"noteId"`
		Title      string                   `json:"title"`
		NotebookID *string                  `json:"notebookId"`
		Lines      []BacklinkLineOutputData `json:"lines"`
	}

	NoteOutputData struct {
		ID               string               `json:"id"`
		NotebookID       *string              `json:"notebookId"`
		Title            string               `json:"title"`
		Body             string               `json:"body"`
		Tags             []string             `json:"tags"`
		Status           string               `json:"status"`
		UpdatedAt        float64              `json:"updatedAt"`
		Pinned           *bool                `json:"pinned,omitempty"`
		SourceTemplateID *string              `json:"sourceTemplateId,omitempty"`
		CreatedAt        *float64             `json:"createdAt,omitempty"`
		DeletedAt        *float64             `json:"deletedAt,omitempty"`
		AgentUnread      *bool                `json:"agentUnread,omitempty"`
		Published        *PublishedOutputData `json:"published,omitempty"`
		Order            *float64             `json:"order,omitempty"`
		Revisions        []RevisionOutputData `json:"revisions,omitempty"`
		ConflictCopy     bool                 `json:"conflictCopy,omitempty"`
	}

	NotebookOutputData struct {
		ID       string   `json:"id"`
		Name     string   `json:"name"`
		ParentID *string  `json:"parentId"`
		Icon     *string  `json:"icon,omitempty"`
		Order    *float64 `json:"order,omitempty"`
	}

	TemplateOutputData struct {
		ID                string         `json:"id"`
		Title             string         `json:"title"`
		Body              string         `json:"body"`
		Category          string         `json:"category,omitempty"`
		Status            string         `json:"status,omitempty"`
		Meta              map[string]any `json:"meta,omitempty"`
		AgentInstructions string         `json:"agentInstructions,omitempty"`
	}

	RevisionOutputData struct {
		Title     string  `json:"title"`
		Body      string  `json:"body"`
		UpdatedAt float64 `json:"updatedAt"`
		SavedAt   float64 `json:"savedAt"`
	}

	PublishedOutputData struct {
		GistID    string  `json:"gistId"`
		URL       string  `json:"url"`
		UpdatedAt float64 `json:"updatedAt"`
	}

	LibraryOutputData struct {
		Notebooks   []NotebookOutputData             `json:"notebooks"`
		Notes       []NoteOutputData                 `json:"notes"`
		Templates   []TemplateOutputData             `json:"templates,omitempty"`
		Activity    map[string]DayActivityOutputData `json:"activity,omitempty"`
		ActivityDay string                           `json:"activityDay,omitempty"`
		ActivityIDs []string                         `json:"activityIds,omitempty"`
	}

	DayActivityOutputData struct {
		Created int `json:"created"`
		Edited  int `json:"edited"`
	}

	SavedEditOutputData struct {
		Note NoteOutputData  `json:"note"`
		Copy *NoteOutputData `json:"copy,omitempty"`
	}

	BulkUndoOutputData struct {
		Notes []NoteOutputData `json:"notes"`
	}

	NotebookTemplateBookOutputData struct {
		Key   string   `json:"key,omitempty"`
		Name  string   `json:"name"`
		Icon  string   `json:"icon,omitempty"`
		Order *float64 `json:"order,omitempty"`
	}

	NotebookTemplateNoteOutputData struct {
		Book  string   `json:"book"`
		Title string   `json:"title"`
		Body  string   `json:"body"`
		Tags  []string `json:"tags,omitempty"`
	}

	NotebookTemplateOutputData struct {
		ID          string                           `json:"id"`
		Title       string                           `json:"title"`
		Description string                           `json:"description"`
		Notebook    NotebookTemplateBookOutputData   `json:"notebook"`
		Children    []NotebookTemplateBookOutputData `json:"children"`
		Tags        []string                         `json:"tags"`
		Notes       []NotebookTemplateNoteOutputData `json:"notes"`
	}
)

func toBacklinkOutputData(note domain.Note, lines []BacklinkLineOutputData) BacklinkOutputData {
	return BacklinkOutputData{NoteID: note.ID, Title: note.Title, NotebookID: note.NotebookID, Lines: lines}
}

func toBacklinkLineOutputData(link markdown.NoteLink) BacklinkLineOutputData {
	return BacklinkLineOutputData{Line: link.Line, Text: link.Text}
}

func toSearchTermOutputDataList(query string) []SearchTermOutputData {
	terms := search.CompileQuery(query)
	data := make([]SearchTermOutputData, 0, len(terms))
	for _, term := range terms {
		if !term.Negative && (term.Field == "" || term.Field == "title") {
			data = append(data, SearchTermOutputData{Field: term.Field, Value: term.Value})
		}
	}
	return data
}

func toPublishedOutputData(published *domain.Published) *PublishedOutputData {
	if published == nil {
		return nil
	}
	data := PublishedOutputData(*published)
	return &data
}

func toRevisionOutputDataList(revisions []domain.Revision) []RevisionOutputData {
	var data []RevisionOutputData
	for _, revision := range revisions {
		data = append(data, RevisionOutputData(revision))
	}
	return data
}

func toNoteOutputData(note domain.Note) NoteOutputData {
	return NoteOutputData{
		ID:               note.ID,
		NotebookID:       note.NotebookID,
		Title:            note.Title,
		Body:             note.Body,
		Tags:             note.Tags,
		Status:           string(note.Status),
		UpdatedAt:        note.UpdatedAt,
		Pinned:           note.Pinned,
		SourceTemplateID: note.SourceTemplateID,
		CreatedAt:        note.CreatedAt,
		DeletedAt:        note.DeletedAt,
		AgentUnread:      note.AgentUnread,
		Published:        toPublishedOutputData(note.Published),
		Order:            note.Order,
		Revisions:        toRevisionOutputDataList(note.Revisions),
		ConflictCopy:     note.ConflictCopy,
	}
}

func toNoteOutputDataList(notes []domain.Note) []NoteOutputData {
	data := make([]NoteOutputData, 0, len(notes))
	for _, note := range notes {
		data = append(data, toNoteOutputData(note))
	}
	return data
}

func toNotebookOutputData(book domain.Notebook) NotebookOutputData {
	return NotebookOutputData(book)
}

func toTemplateOutputDataList(templates []domain.Template) []TemplateOutputData {
	data := make([]TemplateOutputData, 0, len(templates))
	for _, template := range templates {
		data = append(data, TemplateOutputData(template))
	}
	return data
}

func toLibraryOutputData(lib domain.Library) LibraryOutputData {
	data := LibraryOutputData{Notes: toNoteOutputDataList(lib.Notes), Notebooks: make([]NotebookOutputData, 0, len(lib.Notebooks)), ActivityDay: lib.ActivityDay, ActivityIDs: lib.ActivityIDs}
	for _, book := range lib.Notebooks {
		data.Notebooks = append(data.Notebooks, toNotebookOutputData(book))
	}
	if lib.Templates != nil {
		data.Templates = toTemplateOutputDataList(lib.Templates)
	}
	if len(lib.Activity) > 0 {
		data.Activity = make(map[string]DayActivityOutputData, len(lib.Activity))
		for day, activity := range lib.Activity {
			data.Activity[day] = DayActivityOutputData(activity)
		}
	}
	return data
}

func ToNoteOutputData(note domain.Note) NoteOutputData { return toNoteOutputData(note) }

func ToLibraryOutputData(lib domain.Library) LibraryOutputData { return toLibraryOutputData(lib) }

func toNotebookTemplateOutputData(template domain.NotebookTemplate) NotebookTemplateOutputData {
	children := make([]NotebookTemplateBookOutputData, len(template.Children))
	for i, child := range template.Children {
		children[i] = NotebookTemplateBookOutputData(child)
	}
	notes := make([]NotebookTemplateNoteOutputData, len(template.Notes))
	for i, note := range template.Notes {
		notes[i] = NotebookTemplateNoteOutputData(note)
	}
	return NotebookTemplateOutputData{
		ID:          template.ID,
		Title:       template.Title,
		Description: template.Description,
		Notebook:    NotebookTemplateBookOutputData(template.Notebook),
		Children:    children,
		Tags:        template.Tags,
		Notes:       notes,
	}
}

func toNotebookTemplateOutputDataList(templates []domain.NotebookTemplate) []NotebookTemplateOutputData {
	data := make([]NotebookTemplateOutputData, 0, len(templates))
	for _, template := range templates {
		data = append(data, toNotebookTemplateOutputData(template))
	}
	return data
}
