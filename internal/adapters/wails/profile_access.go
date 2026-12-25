package wailsadapter

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

type profileAccess struct {
	unavailable bool
	ctx         context.Context
}

func (a *profileAccess) context() context.Context {
	if a == nil || a.ctx == nil {
		return context.Background()
	}
	return a.ctx
}

func (a *profileAccess) check() apperrors.ApplicationError {
	if a != nil && a.unavailable {
		return apperrors.NewApplicationError(mappings.ProfileAccessLockedError, nil)
	}
	return nil
}
