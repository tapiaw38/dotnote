package library

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=list_notebook_templates.go -destination=mocks/list_notebook_templates_mock.go -package=mocks

type (
	ListNotebookTemplatesUsecase interface {
		Execute(context.Context, ListNotebookTemplatesInput) (*ListNotebookTemplatesOutput, apperrors.ApplicationError)
	}

	listNotebookTemplatesUsecase struct {
		contextFactory appcontext.Factory
	}

	ListNotebookTemplatesInput struct{}

	ListNotebookTemplatesOutput struct {
		Data []NotebookTemplateOutputData `json:"data"`
	}
)

func NewListNotebookTemplatesUsecase(contextFactory appcontext.Factory) ListNotebookTemplatesUsecase {
	return &listNotebookTemplatesUsecase{contextFactory: contextFactory}
}

func (u *listNotebookTemplatesUsecase) Execute(ctx context.Context, input ListNotebookTemplatesInput) (*ListNotebookTemplatesOutput, apperrors.ApplicationError) {
	return &ListNotebookTemplatesOutput{Data: toNotebookTemplateOutputDataList(notebookTemplates(u.contextFactory()))}, nil
}
