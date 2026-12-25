package aiprovider

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompleteSendsProviderSpecificRequestsAndExtractsText(t *testing.T) {
	tests := map[string]struct {
		provider    domain.AIProvider
		purpose     Purpose
		response    string
		wantPath    string
		wantHeader  string
		wantHeaderV string
		wantBodyKey string
		wantBodyNum float64
		wantText    string
	}{
		"anthropic suggestion": {
			provider:    domain.AIProvider{ID: "anthropic", Model: "m"},
			purpose:     PurposeSuggestion,
			response:    `{"content":[{"type":"text","text":"{\"insert\":\" more\"}"}]}`,
			wantPath:    "/",
			wantHeader:  "X-Api-Key",
			wantHeaderV: "secret",
			wantBodyKey: "max_tokens",
			wantBodyNum: 64,
			wantText:    `{"insert":" more"}`,
		},
		"openai responses rewrite": {
			provider:    domain.AIProvider{ID: "openai", Model: "m"},
			purpose:     PurposeRewrite,
			response:    `{"output":[{"content":[{"type":"output_text","text":"done"}]}]}`,
			wantPath:    "/",
			wantHeader:  "Authorization",
			wantHeaderV: "Bearer secret",
			wantBodyKey: "max_output_tokens",
			wantBodyNum: 4096,
			wantText:    "done",
		},
		"custom chat suggestion with api key": {
			provider:    domain.AIProvider{ID: "custom-x", Model: "m", Custom: true, Auth: "api-key"},
			purpose:     PurposeSuggestion,
			response:    `{"choices":[{"message":{"content":"hi"}}]}`,
			wantPath:    "/chat/completions",
			wantHeader:  "Api-Key",
			wantHeaderV: "secret",
			wantBodyKey: "max_tokens",
			wantBodyNum: 512,
			wantText:    "hi",
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var gotHeader, gotPath string
			var gotBody map[string]any
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotHeader = r.Header.Get(tc.wantHeader)
				gotPath = r.URL.Path
				raw, _ := io.ReadAll(r.Body)
				_ = json.Unmarshal(raw, &gotBody)
				_, _ = w.Write([]byte(tc.response))
			}))
			defer server.Close()
			provider := tc.provider
			provider.URL = server.URL

			text, err := NewClient(nil).Complete(context.Background(), Request{Provider: provider, Key: "secret", System: "s", Prompt: "p", Purpose: tc.purpose})

			require.NoError(t, err)
			assert.Equal(t, tc.wantText, text)
			assert.Equal(t, tc.wantPath, gotPath)
			assert.Equal(t, tc.wantHeaderV, gotHeader)
			assert.Equal(t, tc.wantBodyNum, gotBody[tc.wantBodyKey])
		})
	}
}

func TestResponsesRequestLowersReasoningOnlyForReasoningModelSuggestions(t *testing.T) {
	tests := map[string]struct {
		provider      domain.AIProvider
		purpose       Purpose
		wantReasoning any
	}{
		"gpt-5 suggestion":         {provider: domain.AIProvider{ID: "openai", Model: "gpt-5-mini"}, purpose: PurposeSuggestion, wantReasoning: map[string]string{"effort": "low"}},
		"o-series suggestion":      {provider: domain.AIProvider{ID: "openai", Model: "o4-mini"}, purpose: PurposeSuggestion, wantReasoning: map[string]string{"effort": "low"}},
		"gpt-5 rewrite":            {provider: domain.AIProvider{ID: "openai", Model: "gpt-5-mini"}, purpose: PurposeRewrite},
		"non reasoning suggestion": {provider: domain.AIProvider{ID: "openai", Model: "gpt-4.1-nano"}, purpose: PurposeSuggestion},
		"custom chat suggestion":   {provider: domain.AIProvider{ID: "custom-x", Model: "gpt-5-mini", Custom: true, URL: "http://localhost"}, purpose: PurposeSuggestion},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			body, _ := build(Request{Provider: tc.provider, Purpose: tc.purpose}).body.(map[string]any)

			assert.Equal(t, tc.wantReasoning, body["reasoning"])
		})
	}
}

func TestSuggestionsUseLowTemperatureExceptOnReasoningModels(t *testing.T) {
	tests := map[string]struct {
		provider        domain.AIProvider
		purpose         Purpose
		wantTemperature any
	}{
		"custom chat suggestion":      {provider: domain.AIProvider{ID: "custom-x", Model: "llama-3.2-3b", Custom: true, URL: "http://localhost"}, purpose: PurposeSuggestion, wantTemperature: 0.2},
		"anthropic suggestion":        {provider: domain.AIProvider{ID: "anthropic", Model: "claude-haiku-4-5"}, purpose: PurposeSuggestion, wantTemperature: 0.2},
		"openai non reasoning":        {provider: domain.AIProvider{ID: "openai", Model: "gpt-4.1-nano"}, purpose: PurposeSuggestion, wantTemperature: 0.2},
		"openai reasoning suggestion": {provider: domain.AIProvider{ID: "openai", Model: "gpt-5-mini"}, purpose: PurposeSuggestion},
		"custom reasoning suggestion": {provider: domain.AIProvider{ID: "custom-x", Model: "gpt-5-mini", Custom: true, URL: "http://localhost"}, purpose: PurposeSuggestion},
		"custom chat rewrite":         {provider: domain.AIProvider{ID: "custom-x", Model: "llama-3.2-3b", Custom: true, URL: "http://localhost"}, purpose: PurposeRewrite},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			body, _ := build(Request{Provider: tc.provider, Purpose: tc.purpose}).body.(map[string]any)

			assert.Equal(t, tc.wantTemperature, body["temperature"])
		})
	}
}

func TestCompleteMapsFailures(t *testing.T) {
	tests := map[string]struct {
		status  int
		body    string
		wantErr error
	}{
		"unauthorized": {status: 401, body: `{}`, wantErr: ErrAccessRejected},
		"rate limited": {status: 429, body: `{}`, wantErr: ErrRateLimited},
		"bad model":    {status: 400, body: `{}`, wantErr: ErrModelRejected},
		"invalid json": {status: 200, body: `nope`, wantErr: ErrInvalidResponse},
		"no text":      {status: 200, body: `{"content":[]}`, wantErr: ErrNoText},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()

			_, err := NewClient(nil).Complete(context.Background(), Request{Provider: domain.AIProvider{ID: "anthropic", URL: server.URL}, Key: "k"})

			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}
