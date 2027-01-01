//go:build !android && !ios

package wailsadapter

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/localapi"
)

type (
	HTTPAPI struct {
		usecases localapi.Usecases
		access   *profileAccess
	}

	ConfigureHTTPRequest struct {
		Enabled  bool `json:"enabled"`
		Port     int  `json:"port"`
		ReadOnly bool `json:"readOnly"`
	}
)

func NewHTTPAPI(usecases localapi.Usecases) *HTTPAPI {
	return newHTTPAPI(usecases, &profileAccess{})
}

func newHTTPAPI(usecases localapi.Usecases, access *profileAccess) *HTTPAPI {
	return &HTTPAPI{usecases: usecases, access: access}
}

func (a *HTTPAPI) State() (*localapi.GetStateOutput, error) {
	return respond(a.access, func(ctx context.Context) (*localapi.GetStateOutput, apperrors.ApplicationError) {
		return a.usecases.GetState.Execute(ctx, localapi.GetStateInput{})
	})
}

func (a *HTTPAPI) Configure(request ConfigureHTTPRequest) (*localapi.ConfigureOutput, error) {
	return respond(a.access, func(ctx context.Context) (*localapi.ConfigureOutput, apperrors.ApplicationError) {
		return a.usecases.Configure.Execute(ctx, localapi.ConfigureInput(request))
	})
}

func (a *HTTPAPI) RegenerateToken() (*localapi.RegenerateTokenOutput, error) {
	return respond(a.access, func(ctx context.Context) (*localapi.RegenerateTokenOutput, apperrors.ApplicationError) {
		return a.usecases.RegenerateToken.Execute(ctx, localapi.RegenerateTokenInput{})
	})
}

func (a *HTTPAPI) restoreSaved() {
	_, _ = respond(a.access, func(ctx context.Context) (*localapi.StartSavedOutput, apperrors.ApplicationError) {
		return a.usecases.StartSaved.Execute(ctx, localapi.StartSavedInput{})
	})
}
