package captureclient

import "context"

//go:generate mockgen -source=client.go -destination=mocks/client_mock.go -package=mocks

type SaveResult struct {
	ID         string  `json:"id,omitempty"`
	Title      string  `json:"title,omitempty"`
	NotebookID *string `json:"notebookId,omitempty"`
	Discarded  bool    `json:"discarded"`
	Created    bool    `json:"created"`
}

type Client interface {
	Context(context.Context) (*string, error)
	Save(ctx context.Context, title, body string) (SaveResult, error)
}
