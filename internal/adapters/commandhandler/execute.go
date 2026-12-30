package commandhandler

import (
	"context"

	"dotnote/internal/adapters/integrations/commandclient"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/terminal"
)

func (h Handler) execute(ctx context.Context, request commandclient.Request) (any, bool, apperrors.ApplicationError) {
	switch request.Action {
	case "search":
		result, err := h.Library.SearchNotes.Execute(ctx, library.SearchNotesInput{Search: request.Search})
		return result, false, err
	case "notebooks":
		result, err := h.Library.ListNotebooks.Execute(ctx, library.ListNotebooksInput{})
		return result, false, err
	case "resolve":
		result, err := h.Library.ResolveNote.Execute(ctx, library.ResolveNoteInput{Reference: request.Reference})
		return result, false, err
	case "read":
		result, err := h.Library.GetNote.Execute(ctx, library.GetNoteInput{NoteID: request.ID})
		return result, false, err
	case "create":
		result, err := h.Terminal.CreateNote.Execute(ctx, terminal.CreateNoteInput{Title: request.Title, Body: request.Body, NotebookID: request.NotebookID, NotebookReference: request.NotebookRef, Tags: request.Tags})
		return result, err == nil, err
	case "append":
		result, err := h.Library.AppendNote.Execute(ctx, library.AppendNoteInput{NoteID: request.ID, Body: request.Body})
		return result, err == nil && request.Body != "", err
	case "save":
		result, err := h.Library.SaveNoteEdit.Execute(ctx, library.SaveNoteEditInput{NoteID: request.ID, Base: library.NoteText{Title: request.BaseTitle, Body: request.BaseBody}, Edit: library.NoteText{Title: request.Title, Body: request.Body}})
		return result, err == nil, err
	}
	return nil, false, apperrors.NewApplicationError(mappings.RequestInvalidError, nil)
}
