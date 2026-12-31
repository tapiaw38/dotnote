package library

import (
	"dotnote/internal/domain"
)

type (
	ResolveNoteOutputData struct {
		ID         string                    `json:"id,omitempty"`
		Candidates []NoteCandidateOutputData `json:"candidates"`
	}

	NoteCandidateOutputData struct {
		ID         string  `json:"id"`
		Title      string  `json:"title"`
		NotebookID *string `json:"notebookId"`
	}

	NoteOutputData struct {
		ID               string                `json:"id"`
		NotebookID       *string               `json:"notebookId"`
		Title            string                `json:"title"`
		Body             string                `json:"body"`
		Tags             []string              `json:"tags"`
		Status           string                `json:"status"`
		UpdatedAt        float64               `json:"updatedAt"`
		Pinned           *bool                 `json:"pinned,omitempty"`
		SourceTemplateID *string               `json:"sourceTemplateId,omitempty"`
		CreatedAt        *float64              `json:"createdAt,omitempty"`
		DeletedAt        *float64              `json:"deletedAt,omitempty"`
		AgentUnread      *bool                 `json:"agentUnread,omitempty"`
		Published        *PublishedOutputData  `json:"published,omitempty"`
		Order            *float64              `json:"order,omitempty"`
		Revisions        []RevisionOutputData  `json:"revisions,omitempty"`
		ConflictCopy     bool                  `json:"conflictCopy,omitempty"`
		Origin           *NoteOriginOutputData `json:"origin,omitempty"`
	}

	NotebookOutputData struct {
		ID       string   `json:"id"`
		Name     string   `json:"name"`
		ParentID *string  `json:"parentId"`
		Icon     *string  `json:"icon,omitempty"`
		Order    *float64 `json:"order,omitempty"`
	}

	RevisionOutputData struct {
		Title     string  `json:"title"`
		Body      string  `json:"body"`
		UpdatedAt float64 `json:"updatedAt"`
		SavedAt   float64 `json:"savedAt"`
	}

	NoteOriginOutputData struct {
		Client  string `json:"client"`
		Project string `json:"project"`
		Branch  string `json:"branch"`
		Commit  string `json:"commit"`
		At      int64  `json:"at"`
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
)

func toNoteOriginOutputData(origin *domain.NoteOrigin) *NoteOriginOutputData {
	if origin == nil {
		return nil
	}
	return &NoteOriginOutputData{Client: origin.Client, Project: origin.Project, Branch: origin.Branch, Commit: origin.Commit, At: origin.At}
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
		Origin:           toNoteOriginOutputData(note.Origin),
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
