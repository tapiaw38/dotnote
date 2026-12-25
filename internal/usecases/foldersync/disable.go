package foldersync

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=disable.go -destination=mocks/disable_mock.go -package=mocks

type (
	DisableUsecase interface {
		Execute(context.Context, DisableInput) (*DisableOutput, apperrors.ApplicationError)
	}

	disableUsecase struct {
		contextFactory appcontext.Factory
	}

	DisableInput struct {
		NotebookID string
	}

	DisableOutput struct {
		Data []BindingOutputData `json:"data"`
	}
)

func NewDisableUsecase(contextFactory appcontext.Factory) DisableUsecase {
	return &disableUsecase{contextFactory: contextFactory}
}

func (u *disableUsecase) Execute(ctx context.Context, input DisableInput) (*DisableOutput, apperrors.ApplicationError) {
	bindings, err := u.contextFactory().FolderSync.Disable(input.NotebookID)
	if err != nil {
		return nil, engineError(err)
	}
	return &DisableOutput{Data: toBindingOutputDataList(bindings)}, nil
}
