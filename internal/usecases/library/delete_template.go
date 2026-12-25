package library

import (
	"context"
	"slices"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=delete_template.go -destination=mocks/delete_template_mock.go -package=mocks

type (
	DeleteTemplateUsecase interface {
		Execute(context.Context, DeleteTemplateInput) (*DeleteTemplateOutput, apperrors.ApplicationError)
	}

	deleteTemplateUsecase struct {
		contextFactory appcontext.Factory
	}

	DeleteTemplateInput struct {
		TemplateID string
	}

	DeleteTemplateOutput struct{}
)

func NewDeleteTemplateUsecase(contextFactory appcontext.Factory) DeleteTemplateUsecase {
	return &deleteTemplateUsecase{contextFactory: contextFactory}
}

func (u *deleteTemplateUsecase) Execute(ctx context.Context, input DeleteTemplateInput) (*DeleteTemplateOutput, apperrors.ApplicationError) {
	err := updateLibrary(ctx, u.contextFactory(), mappings.LibrarySaveError, func(lib *domain.Library) apperrors.ApplicationError {
		index := slices.IndexFunc(lib.Templates, func(existing domain.Template) bool { return existing.ID == input.TemplateID })
		if index < 0 {
			return apperrors.NewApplicationError(mappings.TemplateGetNotFoundError, nil)
		}
		lib.Templates = slices.Delete(lib.Templates, index, index+1)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &DeleteTemplateOutput{}, nil
}
