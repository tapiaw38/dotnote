//go:build !android && !ios

package wailsadapter

import (
	"context"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/shortcuts"
)

type (
	ShortcutsAPI struct {
		usecases shortcuts.Usecases
		access   *profileAccess
	}

	RegisterShortcutsRequest struct {
		ShowHide  string `json:"showHide"`
		QuickNote string `json:"quickNote"`
	}
)

func NewShortcutsAPI(usecases shortcuts.Usecases) *ShortcutsAPI {
	return newShortcutsAPI(usecases, &profileAccess{})
}

func newShortcutsAPI(usecases shortcuts.Usecases, access *profileAccess) *ShortcutsAPI {
	return &ShortcutsAPI{usecases: usecases, access: access}
}

func (a *ShortcutsAPI) Get() (*shortcuts.GetStatusOutput, error) {
	return respond(a.access, func(ctx context.Context) (*shortcuts.GetStatusOutput, apperrors.ApplicationError) {
		return a.usecases.GetStatus.Execute(ctx, shortcuts.GetStatusInput{})
	})
}

func (a *ShortcutsAPI) Register(request RegisterShortcutsRequest) (*shortcuts.RegisterOutput, error) {
	return respond(a.access, func(ctx context.Context) (*shortcuts.RegisterOutput, apperrors.ApplicationError) {
		return a.usecases.Register.Execute(ctx, shortcuts.RegisterInput{ShowHide: request.ShowHide, QuickNote: request.QuickNote})
	})
}
