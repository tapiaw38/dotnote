package synccodec

import (
	"unicode/utf8"

	"dotnote/internal/domain"
)

func EncodeNote(note domain.Note) ([]byte, error) {
	if !validNote(note) {
		return nil, ErrInvalid
	}
	data := noteData{
		NotebookID: note.NotebookID, Title: note.Title, Body: note.Body, Tags: note.Tags,
		Status: string(note.Status), UpdatedAt: note.UpdatedAt, Pinned: note.Pinned,
		SourceTemplateID: note.SourceTemplateID, CreatedAt: note.CreatedAt, DeletedAt: note.DeletedAt,
		Order: note.Order, ConflictCopy: note.ConflictCopy,
	}
	if note.Published != nil {
		data.Published = &publishedData{GistID: note.Published.GistID, URL: note.Published.URL, UpdatedAt: note.Published.UpdatedAt}
	}
	if note.Origin != nil {
		data.Origin = &originData{Client: note.Origin.Client, Project: note.Origin.Project, Branch: note.Origin.Branch, Commit: note.Origin.Commit, At: note.Origin.At}
	}
	if !validStrings(data) {
		return nil, ErrInvalid
	}
	return encode(KindNote, note.ID, data)
}

func DecodeNote(raw []byte, expectedID string) (domain.Note, error) {
	var data noteData
	if err := decode(raw, KindNote, expectedID, &data); err != nil {
		return domain.Note{}, err
	}
	note := domain.Note{
		ID: expectedID, NotebookID: data.NotebookID, Title: data.Title, Body: data.Body, Tags: data.Tags,
		Status: domain.NoteStatus(data.Status), UpdatedAt: data.UpdatedAt, Pinned: data.Pinned,
		SourceTemplateID: data.SourceTemplateID, CreatedAt: data.CreatedAt, DeletedAt: data.DeletedAt,
		Order: data.Order, ConflictCopy: data.ConflictCopy,
	}
	if data.Published != nil {
		note.Published = &domain.Published{GistID: data.Published.GistID, URL: data.Published.URL, UpdatedAt: data.Published.UpdatedAt}
	}
	if data.Origin != nil {
		note.Origin = &domain.NoteOrigin{Client: data.Origin.Client, Project: data.Origin.Project, Branch: data.Origin.Branch, Commit: data.Origin.Commit, At: data.Origin.At}
	}
	if note.Tags == nil {
		note.Tags = []string{}
	}
	if !validNote(note) {
		return domain.Note{}, ErrInvalid
	}
	return note, nil
}

func validNote(note domain.Note) bool {
	if !note.Status.Valid() || !note.WithinSizeLimit() || !utf8.ValidString(note.ID) || !utf8.ValidString(note.Title) || !utf8.ValidString(note.Body) {
		return false
	}
	return true
}
