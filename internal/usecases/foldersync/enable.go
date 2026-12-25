package foldersync

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=enable.go -destination=mocks/enable_mock.go -package=mocks

type (
	EnableUsecase interface {
		Execute(context.Context, EnableInput) (*EnableOutput, apperrors.ApplicationError)
	}

	enableUsecase struct {
		contextFactory appcontext.Factory
	}

	EnableInput struct {
		Folder     string
		NotebookID string
		Only       []string
	}

	EnableOutput struct {
		Data []BindingOutputData `json:"data"`
	}
)

func NewEnableUsecase(contextFactory appcontext.Factory) EnableUsecase {
	return &enableUsecase{contextFactory: contextFactory}
}

func (u *enableUsecase) Execute(ctx context.Context, input EnableInput) (*EnableOutput, apperrors.ApplicationError) {
	bindings, err := u.contextFactory().FolderSync.Enable(input.Folder, input.NotebookID, input.Only)
	if err != nil {
		return nil, engineError(err)
	}
	return &EnableOutput{Data: toBindingOutputDataList(bindings)}, nil
}
