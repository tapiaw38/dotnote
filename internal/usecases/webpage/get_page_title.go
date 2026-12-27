package webpage

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=get_page_title.go -destination=mocks/get_page_title_mock.go -package=mocks

type (
	GetPageTitleUsecase interface {
		Execute(context.Context, GetPageTitleInput) (*GetPageTitleOutput, apperrors.ApplicationError)
	}

	getPageTitleUsecase struct {
		contextFactory appcontext.Factory
	}

	GetPageTitleInput struct {
		URL string
	}

	GetPageTitleOutput struct {
		Data PageTitleOutputData `json:"data"`
	}
)

func NewGetPageTitleUsecase(contextFactory appcontext.Factory) GetPageTitleUsecase {
	return &getPageTitleUsecase{contextFactory: contextFactory}
}

func (u *getPageTitleUsecase) Execute(ctx context.Context, input GetPageTitleInput) (*GetPageTitleOutput, apperrors.ApplicationError) {
	raw, err := u.contextFactory().Integrations.Web.Title(ctx, input.URL)
	if err != nil {
		return nil, requestError(err, mappings.WebPageMissingError)
	}
	title, err := domain.NewPageTitle(raw)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.WebPageTitleMissingError, err)
	}
	return &GetPageTitleOutput{Data: PageTitleOutputData{Title: title}}, nil
}
