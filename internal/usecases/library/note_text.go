package library

import (
	"context"
	"errors"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"

	"github.com/google/uuid"
)

var errBothChanged = errors.New("note changed on both sides")

type NoteText struct {
	Title string
	Body  string
}

func mergeText(current, base, edit NoteText) (NoteText, bool) {
	title, titleOK := mergeField(current.Title, base.Title, edit.Title)
	body, bodyOK := domain.MergeSyncText(base.Body, current.Body, edit.Body)
	return NoteText{Title: title, Body: body}, titleOK && bodyOK && len(body) <= domain.MaxNoteBytes
}

func mergeField(current, base, edit string) (string, bool) {
	switch {
	case edit == base || edit == current:
		return current, true
	case base == current:
		return edit, true
	}
	return current, false
}

func titleOrUntitled(title string) string {
	if title == "" {
		return "Untitled note"
	}
	return title
}

func keepConflictedCopy(ctx context.Context, app *appcontext.Context, current domain.Note, edit NoteText) (*SaveNoteEditOutput, apperrors.ApplicationError) {
	duplicate := domain.Note{ID: uuid.NewString(), NotebookID: current.NotebookID, Title: titleOrUntitled(edit.Title) + " (conflicted copy)", Body: edit.Body, Tags: append([]string{}, current.Tags...), Status: current.Status, ConflictCopy: true}
	if err := createNote(ctx, app, &duplicate); err != nil {
		return nil, err
	}
	saved, err := app.Repositories.Library.GetNote(ctx, noteFilter(current.ID))
	if err != nil || saved == nil {
		saved = &current
	}
	conflicted := toNoteOutputData(duplicate)
	return &SaveNoteEditOutput{Data: SavedEditOutputData{Note: toNoteOutputData(*saved), Copy: &conflicted}}, nil
}
