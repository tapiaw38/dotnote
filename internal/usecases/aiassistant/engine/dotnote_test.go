package engine

import (
	"context"
	"testing"

	"dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"

	"github.com/stretchr/testify/require"
)

type signedOutAccount struct{}

func (signedOutAccount) AccessToken(context.Context) (string, error) { return "", nil }
func (signedOutAccount) ChatCompletionsURL() string {
	return "https://core.example/ai/chat/completions"
}
func (signedOutAccount) SignedIn() bool { return false }

type switchingAccount struct{ url string }

func (a *switchingAccount) AccessToken(context.Context) (string, error) {
	a.url = "https://new.example/ai/chat/completions"
	return "account-token", nil
}
func (a *switchingAccount) ChatCompletionsURL() string { return a.url }
func (a *switchingAccount) SignedIn() bool             { return true }

func TestAccountCredentialKeepsTheURLReadBeforeTheToken(t *testing.T) {
	account := &switchingAccount{url: "https://core.example/ai/chat/completions"}
	service := New(&memoryRepo{}, &memorySecrets{values: map[string]string{}}, nil)
	provider, token, err := service.accountCredential(Provider{ID: "dotnote"}, account)
	require.NoError(t, err)
	require.Equal(t, "account-token", token)
	require.Equal(t, "https://core.example/ai/chat/completions", provider.URL)
}

func TestDotnoteAIRequiresAccount(t *testing.T) {
	service := New(&memoryRepo{}, &memorySecrets{values: map[string]string{}}, nil)
	service.SetAccount(signedOutAccount{})
	_, err := service.Save(SaveInput{Provider: "dotnote", Model: "dotnote", FastModel: "dotnote"})
	require.Error(t, err)
	var appErr errors.ApplicationError
	require.ErrorAs(t, err, &appErr)
	require.True(t, appErr.IsBasedOn(mappings.AIAccountNeededError))
}
