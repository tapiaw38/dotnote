package librarytest

import (
	"encoding/json"

	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/library"
)

func decodeNote(value any) domain.Note {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	var parsed domain.Note
	if err := libraryformat.UnmarshalNote(raw, &parsed); err != nil {
		panic(err)
	}
	return parsed
}

func decodeLibrary(value any) domain.Library {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	var parsed domain.Library
	if err := libraryformat.UnmarshalLibrary(raw, &parsed); err != nil {
		panic(err)
	}
	return parsed
}

func decodeTemplates(value any) []domain.Template {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(raw, &rows); err != nil {
		panic(err)
	}
	out := make([]domain.Template, len(rows))
	for i, row := range rows {
		if err := libraryformat.UnmarshalTemplate(row, &out[i]); err != nil {
			panic(err)
		}
	}
	return out
}

func decodeNotes(value any) []domain.Note {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(raw, &rows); err != nil {
		panic(err)
	}
	out := make([]domain.Note, len(rows))
	for i, row := range rows {
		if err := libraryformat.UnmarshalNote(row, &out[i]); err != nil {
			panic(err)
		}
	}
	return out
}

func failure(err apperrors.ApplicationError) error {
	if err == nil {
		return nil
	}
	return err
}

func note(data *library.NoteOutputData) *domain.Note {
	converted := decodeNote(data)
	return &converted
}

func fields(value domain.Note) library.NoteFields {
	data := library.ToNoteOutputData(value)
	result := library.NoteFields{ID: data.ID, NotebookID: data.NotebookID, Title: data.Title, Body: data.Body, Tags: data.Tags, Status: data.Status, UpdatedAt: data.UpdatedAt, Pinned: data.Pinned, SourceTemplateID: data.SourceTemplateID, CreatedAt: data.CreatedAt, DeletedAt: data.DeletedAt, AgentUnread: data.AgentUnread, Order: data.Order, ConflictCopy: data.ConflictCopy}
	if data.Published != nil {
		published := library.PublishedFields(*data.Published)
		result.Published = &published
	}
	if data.Origin != nil {
		origin := library.NoteOriginFields(*data.Origin)
		result.Origin = &origin
	}
	for _, revision := range data.Revisions {
		result.Revisions = append(result.Revisions, library.RevisionFields(revision))
	}
	return result
}
