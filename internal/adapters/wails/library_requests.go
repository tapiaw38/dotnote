package wailsadapter

import "dotnote/internal/usecases/library"

type (
	ListBacklinksRequest struct {
		NoteID string `json:"noteId"`
	}

	NoteRequest struct {
		ID               string            `json:"id"`
		NotebookID       *string           `json:"notebookId"`
		Title            string            `json:"title"`
		Body             string            `json:"body"`
		Tags             []string          `json:"tags"`
		Status           string            `json:"status"`
		UpdatedAt        float64           `json:"updatedAt"`
		Pinned           *bool             `json:"pinned,omitempty"`
		SourceTemplateID *string           `json:"sourceTemplateId,omitempty"`
		CreatedAt        *float64          `json:"createdAt,omitempty"`
		DeletedAt        *float64          `json:"deletedAt,omitempty"`
		AgentUnread      *bool             `json:"agentUnread,omitempty"`
		Published        *PublishedRequest `json:"published,omitempty"`
		Order            *float64          `json:"order,omitempty"`
		Revisions        []RevisionRequest `json:"revisions,omitempty"`
		ConflictCopy     bool              `json:"conflictCopy,omitempty"`
	}

	CreateNoteRequest NoteRequest

	PublishedRequest struct {
		GistID    string  `json:"gistId"`
		URL       string  `json:"url"`
		UpdatedAt float64 `json:"updatedAt"`
	}

	RevisionRequest struct {
		Title     string  `json:"title"`
		Body      string  `json:"body"`
		UpdatedAt float64 `json:"updatedAt"`
		SavedAt   float64 `json:"savedAt"`
	}

	NoteTextRequest struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}

	BulkOperationRequest struct {
		Kind       string   `json:"kind"`
		NotebookID *string  `json:"notebookId,omitempty"`
		Tag        string   `json:"tag,omitempty"`
		Status     string   `json:"status,omitempty"`
		Pinned     *bool    `json:"pinned,omitempty"`
		IDs        []string `json:"ids,omitempty"`
	}

	AddNotebookRequest struct {
		ID       string   `json:"id"`
		Name     string   `json:"name"`
		ParentID *string  `json:"parentId"`
		Icon     *string  `json:"icon,omitempty"`
		Order    *float64 `json:"order,omitempty"`
	}

	SaveTemplateRequest struct {
		ID                string         `json:"id"`
		Title             string         `json:"title"`
		Body              string         `json:"body"`
		Category          string         `json:"category,omitempty"`
		Status            string         `json:"status,omitempty"`
		Meta              map[string]any `json:"meta,omitempty"`
		AgentInstructions string         `json:"agentInstructions,omitempty"`
	}

	SearchNotesRequest struct {
		NotebookID *string `json:"notebookId"`
		Search     string  `json:"search"`
		Tag        string  `json:"tag"`
		Status     string  `json:"status"`
		PinnedOnly bool    `json:"pinnedOnly"`
		Order      string  `json:"order"`
	}

	CreateNoteFromTemplateRequest struct {
		TemplateID string   `json:"templateId"`
		NotebookID *string  `json:"notebookId"`
		Tags       []string `json:"tags"`
		Status     string   `json:"status"`
	}

	UpdateNoteRequest struct {
		NoteID string `json:"id"`
		Title  string `json:"title"`
		Body   string `json:"body"`
	}

	UpdateNoteBodyRequest struct {
		NoteID string `json:"id"`
		Body   string `json:"body"`
	}

	SaveNoteEditRequest struct {
		NoteID string          `json:"id"`
		Base   NoteTextRequest `json:"base"`
		Edit   NoteTextRequest `json:"edit"`
	}

	SetNoteStatusRequest struct {
		NoteID string `json:"id"`
		Status string `json:"status"`
	}

	MarkNoteAgentUnreadRequest struct {
		NoteID string `json:"id"`
		Unread bool   `json:"unread"`
	}

	SetNotePinnedRequest struct {
		NoteID string `json:"id"`
		Pinned bool   `json:"pinned"`
	}

	SetNoteTagsRequest struct {
		NoteID string   `json:"id"`
		Tags   []string `json:"tags"`
	}

	DuplicateNoteRequest struct {
		NoteID string `json:"id"`
	}

	MoveNoteRequest struct {
		NoteID     string  `json:"id"`
		NotebookID *string `json:"notebookId"`
	}

	TrashNoteRequest struct {
		NoteID string `json:"id"`
	}

	RestoreNoteRequest struct {
		NoteID string `json:"id"`
	}

	DeleteNoteRequest struct {
		NoteID string `json:"id"`
	}

	BulkUpdateRequest struct {
		NoteIDs   []string             `json:"ids"`
		Operation BulkOperationRequest `json:"op"`
	}

	BulkRestoreRequest struct {
		Notes []NoteRequest `json:"notes"`
	}

	RenameNotebookRequest struct {
		NotebookID string `json:"id"`
		Name       string `json:"name"`
	}

	MoveNotebookRequest struct {
		NotebookID string  `json:"id"`
		ParentID   *string `json:"parentId"`
	}

	DeleteNotebookRequest struct {
		NotebookID string `json:"id"`
	}

	SetNotebookIconRequest struct {
		NotebookID string  `json:"id"`
		Icon       *string `json:"icon"`
	}

	ReorderNotebookRequest struct {
		NotebookID string  `json:"id"`
		ParentID   *string `json:"parentId"`
		BeforeID   *string `json:"beforeId"`
		AfterID    *string `json:"afterId"`
	}

	ReorderNotesRequest struct {
		NoteIDs []string `json:"ids"`
	}

	CreateNotebookFromTemplateRequest struct {
		TemplateID string `json:"templateId"`
	}

	DeleteTemplateRequest struct {
		TemplateID string `json:"id"`
	}

	RestoreRevisionRequest struct {
		NoteID string `json:"id"`
		Index  int    `json:"index"`
	}
)

func (r NoteRequest) fields() library.NoteFields {
	fields := library.NoteFields{
		ID:               r.ID,
		NotebookID:       r.NotebookID,
		Title:            r.Title,
		Body:             r.Body,
		Tags:             r.Tags,
		Status:           r.Status,
		UpdatedAt:        r.UpdatedAt,
		Pinned:           r.Pinned,
		SourceTemplateID: r.SourceTemplateID,
		CreatedAt:        r.CreatedAt,
		DeletedAt:        r.DeletedAt,
		AgentUnread:      r.AgentUnread,
		Order:            r.Order,
		ConflictCopy:     r.ConflictCopy,
	}
	if r.Published != nil {
		published := library.PublishedFields(*r.Published)
		fields.Published = &published
	}
	for _, revision := range r.Revisions {
		fields.Revisions = append(fields.Revisions, library.RevisionFields(revision))
	}
	return fields
}

func noteFields(requests []NoteRequest) []library.NoteFields {
	fields := make([]library.NoteFields, 0, len(requests))
	for _, request := range requests {
		fields = append(fields, request.fields())
	}
	return fields
}

func (r BulkOperationRequest) operation() library.BulkOperation {
	return library.BulkOperation{Kind: r.Kind, NotebookID: r.NotebookID, Tag: r.Tag, Status: r.Status}
}
