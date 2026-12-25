package capturesocket

import (
	"dotnote/internal/adapters/integrations/captureclient"
	"dotnote/internal/platform/unixsocket"
)

const (
	actionContext = "context"
	actionSave    = "save"
	maxRequest    = 256 << 10
)

type (
	request struct {
		Action string `json:"action"`
		Title  string `json:"title"`
		Body   string `json:"body"`
	}

	response[T any] struct {
		Result T      `json:"result"`
		Error  string `json:"error,omitempty"`
	}

	contextResult struct {
		NotebookID *string `json:"notebookId"`
	}
)

func socketPath(profile string) string { return unixsocket.ProfilePath(profile, "capture.sock") }

type saveResult = captureclient.SaveResult
