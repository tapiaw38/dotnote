package foldersync

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/foldersync/engine"
)

//go:generate mockgen -source=relink.go -destination=mocks/relink_mock.go -package=mocks

type (
	RelinkUsecase interface {
		Execute(context.Context, RelinkInput) (*RelinkOutput, apperrors.ApplicationError)
	}

	relinkUsecase struct {
		contextFactory appcontext.Factory
	}

	RelinkInput struct {
		NotebookID string
		Folder     string
	}

	RelinkOutput struct {
		Data LinkResultOutputData `json:"data"`
	}
)

func NewRelinkUsecase(contextFactory appcontext.Factory) RelinkUsecase {
	return &relinkUsecase{contextFactory: contextFactory}
}

func (u *relinkUsecase) Execute(ctx context.Context, input RelinkInput) (*RelinkOutput, apperrors.ApplicationError) {
	result, err := u.contextFactory().FolderSync.Relink(engine.RelinkRequest{NotebookID: input.NotebookID, Folder: input.Folder}, nil)
	if err != nil {
		return nil, engineError(err)
	}
	return &RelinkOutput{Data: ToLinkResultOutputData(result)}, nil
}
