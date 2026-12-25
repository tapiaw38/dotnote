package profiledata

import (
	"context"
	"encoding/json"

	"dotnote/internal/adapters/datasources/profilefiles"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=get_ui_state.go -destination=mocks/get_ui_state_mock.go -package=mocks

type (
	GetUIStateUsecase interface {
		Execute(context.Context, GetUIStateInput) (*GetUIStateOutput, apperrors.ApplicationError)
	}

	getUIStateUsecase struct {
		contextFactory appcontext.Factory
	}

	GetUIStateInput struct{}

	GetUIStateOutput struct {
		Data map[string]json.RawMessage `json:"data"`
	}
)

func NewGetUIStateUsecase(contextFactory appcontext.Factory) GetUIStateUsecase {
	return &getUIStateUsecase{contextFactory: contextFactory}
}

func (u *getUIStateUsecase) Execute(ctx context.Context, input GetUIStateInput) (*GetUIStateOutput, apperrors.ApplicationError) {
	document, err := readDocument(u.contextFactory(), profilefiles.UIStateDocument)
	if err != nil {
		return nil, err
	}
	return &GetUIStateOutput{Data: document}, nil
}
