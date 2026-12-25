package publish

import (
	"context"
	"strings"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=connect.go -destination=mocks/connect_mock.go -package=mocks

type (
	ConnectUsecase interface {
		Execute(context.Context, ConnectInput) (*ConnectOutput, apperrors.ApplicationError)
	}

	connectUsecase struct {
		contextFactory appcontext.Factory
	}

	ConnectInput struct {
		Token string
	}

	ConnectOutput struct {
		Data StateOutputData `json:"data"`
	}
)

func NewConnectUsecase(contextFactory appcontext.Factory) ConnectUsecase {
	return &connectUsecase{contextFactory: contextFactory}
}

func (u *connectUsecase) Execute(ctx context.Context, input ConnectInput) (*ConnectOutput, apperrors.ApplicationError) {
	token := strings.TrimSpace(input.Token)
	if token == "" || len(token) > maxTokenLength || strings.ContainsAny(token, " \t\r\n") {
		return nil, apperrors.NewApplicationError(mappings.PublishTokenInvalidError, nil)
	}
	if err := u.contextFactory().Integrations.GitHubSecrets.Set(secretKey, token); err != nil {
		return nil, apperrors.NewApplicationError(mappings.PublishKeyringLockedError, err)
	}
	return &ConnectOutput{Data: StateOutputData{Configured: true}}, nil
}
