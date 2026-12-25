package library

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=list_templates.go -destination=mocks/list_templates_mock.go -package=mocks

type (
	ListTemplatesUsecase interface {
		Execute(context.Context, ListTemplatesInput) (*ListTemplatesOutput, apperrors.ApplicationError)
	}

	listTemplatesUsecase struct {
		contextFactory appcontext.Factory
	}

	ListTemplatesInput struct{}

	ListTemplatesOutput struct {
		Data []TemplateOutputData `json:"data"`
	}
)

func NewListTemplatesUsecase(contextFactory appcontext.Factory) ListTemplatesUsecase {
	return &listTemplatesUsecase{contextFactory: contextFactory}
}

func (u *listTemplatesUsecase) Execute(ctx context.Context, input ListTemplatesInput) (*ListTemplatesOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	lib, err := getLibrary(ctx, app)
	if err != nil {
		return nil, err
	}
	templates := append(noteTemplates(app), lib.Templates...)
	for i := range templates {
		templates[i].Body, templates[i].AgentInstructions = templates[i].SplitAgentInstructions()
	}
	return &ListTemplatesOutput{Data: toTemplateOutputDataList(templates)}, nil
}
