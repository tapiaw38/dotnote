package account

import (
	"context"
	"testing"

	"dotnote/internal/adapters/integrations"
	"dotnote/internal/adapters/integrations/authapi"
	"dotnote/internal/adapters/integrations/cloudaccount"
	"dotnote/internal/adapters/integrations/syncremote"
	"dotnote/internal/adapters/integrations/syncremote/cloud"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/platform/errors/mappings"

	"github.com/stretchr/testify/require"
)

type stubSession struct {
	signed    bool
	err       error
	challenge domain.DeviceChallenge
	pending   bool
}

func (s stubSession) StartSignIn(context.Context) (domain.DeviceChallenge, error) {
	if s.err != nil {
		return domain.DeviceChallenge{}, s.err
	}
	return s.challenge, nil
}
func (s stubSession) PollSignIn(context.Context) (domain.AccountIdentity, bool, error) {
	if s.err != nil {
		return domain.AccountIdentity{}, false, s.err
	}
	return domain.AccountIdentity{ID: "ada", Email: "ada@example.com", Name: "Ada"}, s.pending, nil
}
func (s stubSession) CancelSignIn()  {}
func (s stubSession) SignOut() error { return s.err }
func (s stubSession) Current() (domain.AccountIdentity, bool) {
	return domain.AccountIdentity{ID: "ada", Email: "ada@example.com"}, s.signed
}
func (s stubSession) AccessToken(context.Context) (string, error) { return "token", s.err }
func (s stubSession) Endpoints() domain.CloudEndpoints {
	return domain.CloudEndpoints{AuthURL: "https://auth.example", CoreURL: "https://core.example"}
}
func (s stubSession) SetEndpoints(domain.CloudEndpoints) error { return s.err }
func (s stubSession) Account(context.Context) (domain.CloudAccount, error) {
	return domain.CloudAccount{SignedIn: true, Entitlements: []string{"ai"}, Identity: domain.AccountIdentity{Email: "ada@example.com"}}, s.err
}
func (s stubSession) ChatCompletionsURL() string { return "https://core.example/ai/chat/completions" }
func (s stubSession) SignedIn() bool             { return s.signed }

type stubStore struct{ err error }

func (s stubStore) Put(context.Context, string, []byte) error   { return s.err }
func (s stubStore) Get(context.Context, string) ([]byte, error) { return nil, s.err }
func (s stubStore) List(context.Context, string, string) ([]syncremote.Object, error) {
	return nil, s.err
}
func (s stubStore) Delete(context.Context, string) error { return s.err }
func (s stubStore) Flush(context.Context, string) error  { return nil }

func TestAccountUseCases(t *testing.T) {
	expired := appcontext.NewFactory(nil, &integrations.Integrations{CloudAccount: stubSession{err: authapi.ErrDeviceExpired}}, appcontext.Config{})
	_, err := NewPollSignInUsecase(expired).Execute(context.Background(), PollSignInInput{})
	require.True(t, err.IsBasedOn(mappings.AccountDeviceExpiredError))

	ok := appcontext.NewFactory(nil, &integrations.Integrations{CloudAccount: stubSession{signed: true, challenge: domain.DeviceChallenge{UserCode: "ABCD-EFGH", LinkURL: "https://panel.example/link?code=ABCD-EFGH", Interval: 5}}, CloudStore: stubStore{}}, appcontext.Config{})
	challenge, err := NewStartSignInUsecase(ok).Execute(context.Background(), StartSignInInput{})
	require.Nil(t, err)
	require.Equal(t, "ABCD-EFGH", challenge.Data.UserCode)
	poll, err := NewPollSignInUsecase(ok).Execute(context.Background(), PollSignInInput{})
	require.Nil(t, err)
	require.True(t, poll.Data.SignedIn)
	account, err := NewGetAccountUsecase(ok).Execute(context.Background(), GetAccountInput{})
	require.Nil(t, err)
	require.Equal(t, []string{"ai"}, account.Data.Entitlements)
	checked, err := NewCheckStorageUsecase(ok).Execute(context.Background(), CheckStorageInput{})
	require.Nil(t, err)
	require.True(t, checked.Data.Ready)

	signedOut := appcontext.NewFactory(nil, &integrations.Integrations{CloudAccount: stubSession{}, CloudStore: stubStore{err: cloud.ErrSignedOut}}, appcontext.Config{})
	_, err = NewCheckStorageUsecase(signedOut).Execute(context.Background(), CheckStorageInput{})
	require.True(t, err.IsBasedOn(mappings.AccountSessionRequiredError))

	invalid := appcontext.NewFactory(nil, &integrations.Integrations{CloudAccount: stubSession{err: cloudaccount.ErrSettings}}, appcontext.Config{})
	_, err = NewStartSignInUsecase(invalid).Execute(context.Background(), StartSignInInput{})
	require.True(t, err.IsBasedOn(mappings.AccountSettingsInvalidError))
}
