package library

import (
	"context"
	"net/url"
	"regexp"
	"strings"

	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=resolve_note.go -destination=mocks/resolve_note_mock.go -package=mocks

type (
	ResolveNoteUsecase interface {
		Execute(context.Context, ResolveNoteInput) (*ResolveNoteOutput, apperrors.ApplicationError)
	}
	resolveNoteUsecase struct{ contextFactory appcontext.Factory }
	ResolveNoteInput   struct{ Reference string }
	ResolveNoteOutput  struct {
		Data ResolveNoteOutputData `json:"data"`
	}
)

var noteLinkID = regexp.MustCompile(`(?i)^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}(#[\p{L}\p{N}_-]+)?$`)

func NewResolveNoteUsecase(factory appcontext.Factory) ResolveNoteUsecase {
	return &resolveNoteUsecase{contextFactory: factory}
}

func (u *resolveNoteUsecase) Execute(ctx context.Context, input ResolveNoteInput) (*ResolveNoteOutput, apperrors.ApplicationError) {
	notes, err := u.contextFactory().Repositories.Library.ListNotes(ctx, libraryRepo.ListNotesFilterOptions{})
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.NoteSearchQueryError, err)
	}
	reference := input.Reference
	if strings.TrimSpace(reference) == "" {
		return &ResolveNoteOutput{Data: ResolveNoteOutputData{Candidates: []NoteCandidateOutputData{}}}, nil
	}
	link := strings.HasPrefix(strings.ToLower(reference), "dotnote:")
	if link {
		decoded, decodeErr := url.PathUnescape(reference[len("dotnote:"):])
		if decodeErr != nil {
			return &ResolveNoteOutput{Data: ResolveNoteOutputData{Candidates: []NoteCandidateOutputData{}}}, nil
		}
		reference = strings.TrimPrefix(decoded, "//")
		if !noteLinkID.MatchString(reference) {
			return &ResolveNoteOutput{Data: ResolveNoteOutputData{Candidates: []NoteCandidateOutputData{}}}, nil
		}
		reference, _, _ = strings.Cut(reference, "#")
	}
	result := ResolveNoteOutputData{Candidates: []NoteCandidateOutputData{}}
	for _, note := range notes {
		if strings.EqualFold(note.ID, reference) {
			candidate := NoteCandidateOutputData{ID: note.ID, Title: note.Title, NotebookID: note.NotebookID}
			return &ResolveNoteOutput{Data: ResolveNoteOutputData{ID: note.ID, Candidates: []NoteCandidateOutputData{candidate}}}, nil
		}
	}
	for _, note := range notes {
		idMatches := len(reference) >= 4 && strings.HasPrefix(strings.ToLower(note.ID), strings.ToLower(reference))
		if link {
			idMatches = strings.EqualFold(note.ID, reference)
		}
		if idMatches || (!link && note.Title == reference) {
			result.Candidates = append(result.Candidates, NoteCandidateOutputData{ID: note.ID, Title: note.Title, NotebookID: note.NotebookID})
		}
	}
	if len(result.Candidates) == 1 {
		result.ID = result.Candidates[0].ID
	}
	return &ResolveNoteOutput{Data: result}, nil
}
