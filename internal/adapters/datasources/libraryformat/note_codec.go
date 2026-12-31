package libraryformat

import (
	"encoding/json"
	"slices"

	"dotnote/internal/domain"
	"dotnote/internal/platform/utils"
)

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
	var origin *NoteOriginJSON
	if note.Origin != nil {
		origin = &NoteOriginJSON{Client: note.Origin.Client, Project: note.Origin.Project, Branch: note.Origin.Branch, Commit: note.Origin.Commit, At: note.Origin.At}
	}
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
		Origin:           origin,
	}
}

func FromNoteJSON(note NoteJSON) domain.Note {
	var origin *domain.NoteOrigin
	if note.Origin != nil {
		origin = &domain.NoteOrigin{Client: note.Origin.Client, Project: note.Origin.Project, Branch: note.Origin.Branch, Commit: note.Origin.Commit, At: note.Origin.At}
	}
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
		Origin:           origin,
	}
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

func MarshalPublished(published *domain.Published) ([]byte, error) {
	return json.Marshal(ToPublishedJSON(published))
}
