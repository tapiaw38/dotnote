package foldersync

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=recreate_file.go -destination=mocks/recreate_file_mock.go -package=mocks

type (
	RecreateFileUsecase interface {
		Execute(context.Context, RecreateFileInput) (*RecreateFileOutput, apperrors.ApplicationError)
	}

	recreateFileUsecase struct {
		contextFactory appcontext.Factory
	}

	RecreateFileInput struct {
		NotebookID string
		NoteID     string
	}

	RecreateFileOutput struct {
		Data []BindingOutputData `json:"data"`
	}
)

func NewRecreateFileUsecase(contextFactory appcontext.Factory) RecreateFileUsecase {
	return &recreateFileUsecase{contextFactory: contextFactory}
}

func (u *recreateFileUsecase) Execute(ctx context.Context, input RecreateFileInput) (*RecreateFileOutput, apperrors.ApplicationError) {
	bindings, err := u.contextFactory().FolderSync.RecreateFile(input.NotebookID, input.NoteID)
	if err != nil {
		return nil, engineError(err)
	}
	return &RecreateFileOutput{Data: toBindingOutputDataList(bindings)}, nil
}
