package capturesocket

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"time"

	"dotnote/internal/adapters/integrations/captureclient"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

const (
	dialTimeout    = time.Second
	defaultTimeout = 4 * time.Second
)

type client struct{ socket string }

func NewClient(profile string) captureclient.Client {
	return &client{socket: socketPath(profile)}
}

func call[T any](ctx context.Context, socket string, message request) (T, error) {
	var none T
	dialer := net.Dialer{Timeout: dialTimeout}
	connection, err := dialer.DialContext(ctx, "unix", socket)
	if err != nil {
		return none, apperrors.NewApplicationError(mappings.CaptureUnavailableError, err)
	}
	defer connection.Close()
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(defaultTimeout)
	}
	_ = connection.SetDeadline(deadline)
	if err := json.NewEncoder(connection).Encode(message); err != nil {
		return none, apperrors.NewApplicationError(mappings.CaptureNoResponseError, err)
	}
	var reply response[T]
	if err := json.NewDecoder(connection).Decode(&reply); err != nil {
		return none, apperrors.NewApplicationError(mappings.CaptureNoResponseError, err)
	}
	if reply.Error != "" {
		return none, apperrors.NewApplicationError(mappings.CaptureRejectedError, errors.New(reply.Error)).WithMessage(reply.Error)
	}
	return reply.Result, nil
}

func (c *client) Context(ctx context.Context) (*string, error) {
	result, err := call[contextResult](ctx, c.socket, request{Action: actionContext})
	return result.NotebookID, err
}

func (c *client) Save(ctx context.Context, title, body string) (saveResult, error) {
	return call[saveResult](ctx, c.socket, request{Action: actionSave, Title: title, Body: body})
}
