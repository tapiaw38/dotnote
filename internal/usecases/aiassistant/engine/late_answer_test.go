package engine

import (
	"context"
	"testing"

	"dotnote/internal/adapters/integrations/aiprovider"
)

type lateClient struct {
	aiprovider.Client
	beforeAnswer func()
}

func (c lateClient) Complete(context.Context, aiprovider.Request) (string, error) {
	c.beforeAnswer()
	return `{"insert":" next"}`, nil
}

func TestSuggestionCancelledWhileItsAnswerArrivesIsDropped(t *testing.T) {
	cases := map[string]struct {
		beforeAnswer func(*testing.T, *Service)
		want         string
	}{
		"not cancelled":         {beforeAnswer: func(*testing.T, *Service) {}, want: " next"},
		"another one cancelled": {beforeAnswer: func(_ *testing.T, s *Service) { s.CancelSuggestion("other") }, want: " next"},
		"cancelled":             {beforeAnswer: func(_ *testing.T, s *Service) { s.CancelSuggestion("current") }},
		"suggestions disabled": {beforeAnswer: func(t *testing.T, s *Service) {
			if _, err := s.SetSuggestions(false); err != nil {
				t.Error(err)
			}
		}},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			repo := &memoryRepo{cfg: Config{Active: "openai", Suggestions: true, Providers: []Provider{{ID: "openai", Configured: true, Model: "large", FastModel: "fast"}}}}
			client := &lateClient{}
			service := New(repo, &memorySecrets{values: map[string]string{"openai": "secret-key"}}, client)
			client.beforeAnswer = func() { test.beforeAnswer(t, service) }
			if got := service.Suggest(SuggestInput{ID: "current", Before: "Current"}); got != test.want {
				t.Fatalf("suggestion = %q, want %q", got, test.want)
			}
		})
	}
}
