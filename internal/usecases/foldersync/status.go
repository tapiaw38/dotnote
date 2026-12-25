package foldersync

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=status.go -destination=mocks/status_mock.go -package=mocks

type (
	StatusUsecase interface {
		Execute(context.Context, StatusInput) (*StatusOutput, apperrors.ApplicationError)
	}

	statusUsecase struct {
		contextFactory appcontext.Factory
	}

	StatusInput struct{}

	StatusOutput struct {
		Data []BindingOutputData `json:"data"`
	}
)

func NewStatusUsecase(contextFactory appcontext.Factory) StatusUsecase {
	return &statusUsecase{contextFactory: contextFactory}
}

func (u *statusUsecase) Execute(ctx context.Context, input StatusInput) (*StatusOutput, apperrors.ApplicationError) {
	return &StatusOutput{Data: toBindingOutputDataList(u.contextFactory().FolderSync.Status())}, nil
}
