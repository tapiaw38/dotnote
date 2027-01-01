//go:build !android && !ios

package wailsadapter

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/terminal"
)

type TerminalAPI struct {
	usecases terminal.Usecases
	access   *profileAccess
}

type ConfigureTerminalRequest struct {
	Enabled bool `json:"enabled"`
}

func NewTerminalAPI(usecases terminal.Usecases) *TerminalAPI {
	return &TerminalAPI{usecases: usecases, access: &profileAccess{}}
}

func newTerminalAPI(usecases terminal.Usecases, access *profileAccess) *TerminalAPI {
	return &TerminalAPI{usecases: usecases, access: access}
}

func (a *TerminalAPI) State() (*terminal.GetStateOutput, error) {
	return respond(a.access, func(ctx context.Context) (*terminal.GetStateOutput, apperrors.ApplicationError) {
		return a.usecases.GetState.Execute(ctx, terminal.GetStateInput{})
	})
}

func (a *TerminalAPI) Configure(request ConfigureTerminalRequest) (*terminal.ConfigureOutput, error) {
	return respond(a.access, func(ctx context.Context) (*terminal.ConfigureOutput, apperrors.ApplicationError) {
		return a.usecases.Configure.Execute(ctx, terminal.ConfigureInput{Enabled: request.Enabled})
	})
}
