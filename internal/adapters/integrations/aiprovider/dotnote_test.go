package aiprovider

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestDotnoteAIUsesAccountSessionAndUsageHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/ai/chat/completions", r.URL.Path)
		require.Equal(t, "Bearer session-token", r.Header.Get("Authorization"))
		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		require.Equal(t, "dotnote", body["model"])
		w.Header().Set("X-Dotnote-Usage-Remaining", "1200")
		w.Header().Set("X-Dotnote-Usage-Reset", "2027-02-01")
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"rewritten"}}]}`)
	}))
	defer server.Close()
	providerClient := NewClient(server.Client())
	text, err := providerClient.Complete(context.Background(), Request{
		Provider: domain.AIProvider{ID: "dotnote", Auth: "account", Model: "dotnote", URL: server.URL + "/ai/chat/completions"},
		Key:      "session-token", System: "s", Prompt: "p", Purpose: PurposeRewrite,
	})
	require.NoError(t, err)
	require.Equal(t, "rewritten", text)
	remaining, reset := providerClient.(*client).LastUsage()
	require.Equal(t, "1200", remaining)
	require.Equal(t, "2027-02-01", reset)
}

func TestDotnoteAIMapsBalanceAndSessionErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer empty" {
			w.WriteHeader(http.StatusPaymentRequired)
			_, _ = w.Write([]byte(`{"code":"ai:usage"}`))
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"code":"ai:account"}`))
	}))
	defer server.Close()
	client := NewClient(server.Client())
	provider := domain.AIProvider{ID: "dotnote", Auth: "account", Model: "dotnote", URL: server.URL + "/ai/chat/completions"}
	_, err := client.Complete(context.Background(), Request{Provider: provider, Key: "empty", Prompt: "p"})
	require.ErrorIs(t, err, ErrUsageLimit)
	_, err = client.Complete(context.Background(), Request{Provider: provider, Key: "gone", Prompt: "p"})
	require.ErrorIs(t, err, ErrAccountNeeded)
}

func TestDotnoteAIMapsMissingPlan(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"code":"ai:entitlement"}`))
	}))
	defer server.Close()
	_, err := NewClient(server.Client()).Complete(context.Background(), Request{
		Provider: domain.AIProvider{ID: "dotnote", Auth: "account", Model: "dotnote-ai-chat", URL: server.URL + "/ai/chat/completions"},
		Key:      "session-token", Prompt: "p",
	})
	require.ErrorIs(t, err, ErrEntitlement)
}

func TestDotnoteAIMapsFreePlanErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer ended" {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"code":"ai:entitlement:free-ended"}`))
			return
		}
		w.WriteHeader(http.StatusPaymentRequired)
		_, _ = w.Write([]byte(`{"code":"ai:usage:free"}`))
	}))
	defer server.Close()
	client := NewClient(server.Client())
	provider := domain.AIProvider{ID: "dotnote", Auth: "account", Model: "dotnote", URL: server.URL + "/ai/chat/completions"}
	_, err := client.Complete(context.Background(), Request{Provider: provider, Key: "ended", Prompt: "p"})
	require.ErrorIs(t, err, ErrFreeMonthEnded)
	_, err = client.Complete(context.Background(), Request{Provider: provider, Key: "used", Prompt: "p"})
	require.ErrorIs(t, err, ErrFreeUsageLimit)
}
