package engine

import "context"

//go:generate mockgen -source=engine.go -destination=mocks/engine_mock.go -package=mocks

type Engine interface {
	Get() State
	Save(SaveInput) (State, error)
	Remove(id string) (State, error)
	Test(ctx context.Context, id string) error
	Rewrite(context.Context, RewriteInput) (string, error)
	Suggest(SuggestInput) string
	CancelSuggestion(id ...string)
	SetSuggestions(enabled bool) (State, error)
	SetLinkedContext(enabled bool) (State, error)
}
