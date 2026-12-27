package library

import (
	"context"
	"slices"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=save_template.go -destination=mocks/save_template_mock.go -package=mocks

type (
	SaveTemplateUsecase interface {
		Execute(context.Context, SaveTemplateInput) (*SaveTemplateOutput, apperrors.ApplicationError)
	}

	saveTemplateUsecase struct {
		contextFactory appcontext.Factory
	}

	SaveTemplateInput struct {
		Template TemplateFields
	}

	SaveTemplateOutput struct{}
)

func NewSaveTemplateUsecase(contextFactory appcontext.Factory) SaveTemplateUsecase {
	return &saveTemplateUsecase{contextFactory: contextFactory}
}

func (u *saveTemplateUsecase) Execute(ctx context.Context, input SaveTemplateInput) (*SaveTemplateOutput, apperrors.ApplicationError) {
	err := updateLibrary(ctx, u.contextFactory(), mappings.LibrarySaveError, func(lib *domain.Library) apperrors.ApplicationError {
		template := input.Template.toDomain()
		index := slices.IndexFunc(lib.Templates, func(existing domain.Template) bool { return existing.ID == template.ID })
		if index < 0 {
			lib.Templates = append(lib.Templates, template)
			return nil
		}
		lib.Templates[index] = template.EditedFrom(lib.Templates[index])
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &SaveTemplateOutput{}, nil
}
