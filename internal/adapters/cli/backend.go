package cli

import (
	"context"

	"dotnote/internal/adapters/integrations/commandclient"
)

type Backend interface {
	Search(context.Context, string) (commandclient.Response, error)
	Notebooks(context.Context) (commandclient.Response, error)
	Resolve(context.Context, string) (commandclient.Response, error)
	Read(context.Context, string) (commandclient.Response, error)
	Create(context.Context, string, string, *string, []string) (commandclient.Response, error)
	Save(context.Context, string, string, string, string, string) (commandclient.Response, error)
	Append(context.Context, string, string) (commandclient.Response, error)
}

var _ Backend = (*Executor)(nil)

func (e *Executor) Search(ctx context.Context, search string) (commandclient.Response, error) {
	return e.Call(ctx, commandclient.Request{Action: "search", Search: search})
}

func (e *Executor) Notebooks(ctx context.Context) (commandclient.Response, error) {
	return e.Call(ctx, commandclient.Request{Action: "notebooks"})
}

func (e *Executor) Resolve(ctx context.Context, reference string) (commandclient.Response, error) {
	return e.Call(ctx, commandclient.Request{Action: "resolve", Reference: reference})
}

func (e *Executor) Read(ctx context.Context, id string) (commandclient.Response, error) {
	return e.Call(ctx, commandclient.Request{Action: "read", ID: id})
}

func (e *Executor) Create(ctx context.Context, title, body string, notebookID *string, tags []string) (commandclient.Response, error) {
	return e.Call(ctx, commandclient.Request{Action: "create", Title: title, Body: body, NotebookRef: notebookID, Tags: tags})
}

func (e *Executor) Save(ctx context.Context, id, baseTitle, baseBody, title, body string) (commandclient.Response, error) {
	return e.Call(ctx, commandclient.Request{Action: "save", ID: id, BaseTitle: baseTitle, BaseBody: baseBody, Title: title, Body: body})
}

func (e *Executor) Append(ctx context.Context, id, body string) (commandclient.Response, error) {
	return e.Call(ctx, commandclient.Request{Action: "append", ID: id, Body: body})
}
