package library

import (
	"context"
	"slices"
	"sort"
	"strings"

	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=list_backlinks.go -destination=mocks/list_backlinks_mock.go -package=mocks

type (
	ListBacklinksUsecase interface {
		Execute(context.Context, ListBacklinksInput) (*ListBacklinksOutput, apperrors.ApplicationError)
	}

	listBacklinksUsecase struct {
		contextFactory appcontext.Factory
	}

	ListBacklinksInput struct {
		NoteID      string
		NotebookIDs []string
	}

	ListBacklinksOutput struct {
		Data []BacklinkOutputData `json:"data"`
	}
)

func NewListBacklinksUsecase(contextFactory appcontext.Factory) ListBacklinksUsecase {
	return &listBacklinksUsecase{contextFactory: contextFactory}
}

func (u *listBacklinksUsecase) Execute(ctx context.Context, input ListBacklinksInput) (*ListBacklinksOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	candidates, err := app.Repositories.Library.ListLinkCandidates(ctx, libraryRepo.ListLinkCandidatesFilterOptions{TargetID: input.NoteID})
	if err != nil {
		return nil, apperrors.Wrap(mappings.LibraryLoadQueryError, err)
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].UpdatedAt != candidates[j].UpdatedAt {
			return candidates[i].UpdatedAt > candidates[j].UpdatedAt
		}
		return candidates[i].ID < candidates[j].ID
	})
	data := []BacklinkOutputData{}
	for _, note := range candidates {
		if strings.EqualFold(note.ID, input.NoteID) || !inNotebooks(note, input.NotebookIDs) {
			continue
		}
		lines := []BacklinkLineOutputData{}
		for _, link := range app.Integrations.Renderer.NoteLinks(note.Body) {
			if strings.EqualFold(link.TargetID, input.NoteID) {
				lines = append(lines, toBacklinkLineOutputData(link))
			}
		}
		if len(lines) > 0 {
			data = append(data, toBacklinkOutputData(note, lines))
		}
	}
	return &ListBacklinksOutput{Data: data}, nil
}

func inNotebooks(note domain.Note, notebookIDs []string) bool {
	return notebookIDs == nil || note.NotebookID != nil && slices.Contains(notebookIDs, *note.NotebookID)
}
