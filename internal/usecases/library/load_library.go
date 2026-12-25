package library

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=load_library.go -destination=mocks/load_library_mock.go -package=mocks

type (
	LoadLibraryUsecase interface {
		Execute(context.Context, LoadLibraryInput) (*LoadLibraryOutput, apperrors.ApplicationError)
	}

	loadLibraryUsecase struct {
		contextFactory appcontext.Factory
	}

	LoadLibraryInput struct{}

	LoadLibraryOutput struct {
		Data LibraryOutputData `json:"data"`
	}
)

func NewLoadLibraryUsecase(contextFactory appcontext.Factory) LoadLibraryUsecase {
	return &loadLibraryUsecase{contextFactory: contextFactory}
}

func (u *loadLibraryUsecase) Execute(ctx context.Context, input LoadLibraryInput) (*LoadLibraryOutput, apperrors.ApplicationError) {
	lib, err := loadCurrentLibrary(ctx, u.contextFactory())
	if err != nil {
		return nil, err
	}
	return &LoadLibraryOutput{Data: toLibraryOutputData(*lib)}, nil
}
