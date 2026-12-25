package foldersync

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/foldersync/engine"
)

//go:generate mockgen -source=check_relink.go -destination=mocks/check_relink_mock.go -package=mocks

type (
	CheckRelinkUsecase interface {
		Execute(context.Context, CheckRelinkInput) (*CheckRelinkOutput, apperrors.ApplicationError)
	}

	checkRelinkUsecase struct {
		contextFactory appcontext.Factory
	}

	CheckRelinkInput struct {
		NotebookID string
		Folder     string
	}

	CheckRelinkOutput struct {
		Data RelinkPreviewOutputData `json:"data"`
	}
)

func NewCheckRelinkUsecase(contextFactory appcontext.Factory) CheckRelinkUsecase {
	return &checkRelinkUsecase{contextFactory: contextFactory}
}

func (u *checkRelinkUsecase) Execute(ctx context.Context, input CheckRelinkInput) (*CheckRelinkOutput, apperrors.ApplicationError) {
	preview, err := u.contextFactory().FolderSync.CheckRelink(engine.RelinkRequest{NotebookID: input.NotebookID, Folder: input.Folder})
	if err != nil {
		return nil, engineError(err)
	}
	return &CheckRelinkOutput{Data: RelinkPreviewOutputData(preview)}, nil
}
