package foldersync

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=sync_now.go -destination=mocks/sync_now_mock.go -package=mocks

type (
	SyncNowUsecase interface {
		Execute(context.Context, SyncNowInput) (*SyncNowOutput, apperrors.ApplicationError)
	}

	syncNowUsecase struct {
		contextFactory appcontext.Factory
	}

	SyncNowInput struct{}

	SyncNowOutput struct{}
)

func NewSyncNowUsecase(contextFactory appcontext.Factory) SyncNowUsecase {
	return &syncNowUsecase{contextFactory: contextFactory}
}

func (u *syncNowUsecase) Execute(ctx context.Context, input SyncNowInput) (*SyncNowOutput, apperrors.ApplicationError) {
	if err := u.contextFactory().FolderSync.SyncNow(); err != nil {
		return nil, engineError(err)
	}
	return &SyncNowOutput{}, nil
}
