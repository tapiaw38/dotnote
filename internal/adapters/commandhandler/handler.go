package commandhandler

import (
	"context"
	"encoding/json"

	"dotnote/internal/adapters/integrations/commandclient"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/terminal"
)

type Handler struct {
	Library  library.Usecases
	Terminal terminal.Usecases
	OnChange func()
}

func (h Handler) Call(ctx context.Context, request commandclient.Request) (commandclient.Response, error) {
	state, err := h.Terminal.GetState.Execute(ctx, terminal.GetStateInput{})
	if err != nil {
		return failure(err), nil
	}
	if !state.Data.Enabled {
		return failure(apperrors.NewApplicationError(mappings.TerminalDisabledError, nil)), nil
	}
	output, changed, appErr := h.execute(ctx, request)
	if appErr != nil {
		return failure(appErr), nil
	}
	data, marshalErr := json.Marshal(output)
	if marshalErr != nil {
		return commandclient.Response{}, marshalErr
	}
	if changed && h.OnChange != nil {
		h.OnChange()
	}
	return commandclient.Response{Data: data}, nil
}

func failure(err apperrors.ApplicationError) commandclient.Response {
	return commandclient.Response{Error: err.Message(), Code: err.Code()}
}
