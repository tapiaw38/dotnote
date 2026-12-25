package agent

import (
	"errors"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/unixsocket"
)

func engineError(err error) apperrors.ApplicationError {
	return apperrors.Wrap(mappings.AgentRequestInternalError, err)
}

func socketError(err error) apperrors.ApplicationError {
	switch {
	case errors.Is(err, unixsocket.ErrListening):
		return apperrors.NewApplicationError(mappings.AgentSocketListeningConflictError, err)
	case errors.Is(err, unixsocket.ErrOccupied):
		return apperrors.NewApplicationError(mappings.AgentSocketOccupiedConflictError, err)
	}
	return apperrors.Wrap(mappings.AgentSocketInternalError, err)
}

func startSocket(app *appcontext.Context, restoreOnLaunch bool) apperrors.ApplicationError {
	if err := app.Integrations.AgentSocket.Start(); err != nil {
		_, _ = app.Agent.Configure(false, nil, false, &restoreOnLaunch)
		return socketError(err)
	}
	return nil
}
