package agent

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=call_tool.go -destination=mocks/call_tool_mock.go -package=mocks

type (
	CallToolUsecase interface {
		Execute(context.Context, CallToolInput) (*CallToolOutput, apperrors.ApplicationError)
	}

	callToolUsecase struct {
		contextFactory appcontext.Factory
	}

	CallToolInput struct {
		SessionID string
		Tool      string
		Arguments map[string]any
	}

	CallToolOutput struct {
		Data any `json:"data"`
	}
)

func NewCallToolUsecase(contextFactory appcontext.Factory) CallToolUsecase {
	return &callToolUsecase{contextFactory: contextFactory}
}

func (u *callToolUsecase) Execute(ctx context.Context, input CallToolInput) (*CallToolOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	result, err := app.Agent.Dispatch(input.SessionID, input.Tool, input.Arguments)
	if err != nil {
		return nil, engineError(err)
	}
	app.Agent.Emit()
	return &CallToolOutput{Data: result}, nil
}
