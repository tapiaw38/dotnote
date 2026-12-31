package commandclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"time"

	"dotnote/internal/platform/unixsocket"
)

type client struct{ path string }

func New(profile string) Client {
	return &client{path: unixsocket.ProfilePath(profile, "commands.sock")}
}

func (c *client) Call(ctx context.Context, request Request) (Response, error) {
	var response Response
	connection, err := (&net.Dialer{Timeout: time.Second}).DialContext(ctx, "unix", c.path)
	if err != nil {
		return response, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer connection.Close()
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(30 * time.Second)
	}
	if err := connection.SetDeadline(deadline); err != nil {
		return response, err
	}
	encoder := json.NewEncoder(connection)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(request); err != nil {
		var rejected Response
		if json.NewDecoder(connection).Decode(&rejected) == nil && rejected.Error != "" {
			return rejected, nil
		}
		return response, requestError(request, err)
	}
	if err := json.NewDecoder(connection).Decode(&response); err != nil {
		return response, requestError(request, err)
	}
	return response, nil
}

func requestError(request Request, cause error) error {
	switch request.Action {
	case "create", "save", "append":
		return ErrOutcomeUnknown
	default:
		return cause
	}
}
