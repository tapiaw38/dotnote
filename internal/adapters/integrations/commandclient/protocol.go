package commandclient

import (
	"context"
	"encoding/json"
	"errors"
)

var ErrUnavailable = errors.New("command socket unavailable")
var ErrOutcomeUnknown = errors.New("The result is unknown because the app disconnected. Check the note before retrying.")

type Request struct {
	Action      string   `json:"action"`
	Reference   string   `json:"reference,omitempty"`
	Search      string   `json:"search,omitempty"`
	ID          string   `json:"id,omitempty"`
	Title       string   `json:"title,omitempty"`
	Body        string   `json:"body,omitempty"`
	NotebookID  *string  `json:"notebookId,omitempty"`
	NotebookRef *string  `json:"notebookRef,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	BaseTitle   string   `json:"baseTitle,omitempty"`
	BaseBody    string   `json:"baseBody,omitempty"`
}

type Response struct {
	Data  json.RawMessage `json:"data,omitempty"`
	Error string          `json:"error,omitempty"`
	Code  string          `json:"code,omitempty"`
}

type Client interface {
	Call(context.Context, Request) (Response, error)
}
