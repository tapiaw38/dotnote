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

func TestDotnoteAIRequiresAccount(t *testing.T) {
	service := New(&memoryRepo{}, &memorySecrets{values: map[string]string{}}, nil)
	service.SetAccount(signedOutAccount{})
	_, err := service.Save(SaveInput{Provider: "dotnote", Model: "dotnote", FastModel: "dotnote"})
	require.Error(t, err)
	var appErr errors.ApplicationError
	require.ErrorAs(t, err, &appErr)
	require.True(t, appErr.IsBasedOn(mappings.AIAccountNeededError))
}
