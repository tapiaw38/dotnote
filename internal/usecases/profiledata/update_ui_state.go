package profiledata

import (
	"context"

	"dotnote/internal/adapters/datasources/profilefiles"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=update_ui_state.go -destination=mocks/update_ui_state_mock.go -package=mocks

type (
	UpdateUIStateUsecase interface {
		Execute(context.Context, UpdateUIStateInput) (*UpdateUIStateOutput, apperrors.ApplicationError)
	}

	updateUIStateUsecase struct {
		contextFactory appcontext.Factory
	}

	UpdateUIStateInput struct {
		Patch map[string]any
	}

	UpdateUIStateOutput struct{}
)

func NewUpdateUIStateUsecase(contextFactory appcontext.Factory) UpdateUIStateUsecase {
	return &updateUIStateUsecase{contextFactory: contextFactory}
}

func (u *updateUIStateUsecase) Execute(ctx context.Context, input UpdateUIStateInput) (*UpdateUIStateOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	values, appErr := rawValues(input.Patch)
	if appErr != nil {
		return nil, appErr
	}
	current, appErr := readDocument(app, profilefiles.UIStateDocument)
	if appErr != nil {
		return nil, appErr
	}
	if appErr := writeDocument(app, profilefiles.UIStateDocument, current, values); appErr != nil {
		return nil, appErr
	}
	return &UpdateUIStateOutput{}, nil
}
