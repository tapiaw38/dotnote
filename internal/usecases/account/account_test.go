package account

import (
	"context"
	"testing"

	"dotnote/internal/adapters/integrations"
	"dotnote/internal/adapters/integrations/authapi"
	"dotnote/internal/adapters/integrations/cloudaccount"
	"dotnote/internal/adapters/integrations/synccloud"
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

func (s stubStore) GetLibrary(context.Context) (*synccloud.Library, error) { return nil, s.err }
func (s stubStore) CreateLibrary(context.Context, synccloud.Library) (*synccloud.Library, error) {
	return nil, s.err
}
func (s stubStore) DeleteLibrary(context.Context, string) error              { return s.err }
func (s stubStore) Upload(context.Context, string, []synccloud.Object) error { return s.err }
func (s stubStore) Commit(context.Context, string, []synccloud.Change) ([]synccloud.Result, error) {
	return nil, s.err
}
func (s stubStore) Changes(context.Context, string, int64) (synccloud.ChangesPage, error) {
	return synccloud.ChangesPage{}, s.err
}
func (s stubStore) Download(context.Context, string, []string) ([]synccloud.Object, error) {
	return nil, s.err
}
func (s stubStore) GetPreferences(context.Context) (bool, error) { return true, s.err }
func (s stubStore) PutPreferences(context.Context, bool) (bool, error) {
	return true, s.err
}
func (s stubStore) ReportUnused(context.Context, string, []synccloud.UnusedItem) (int, error) {
	return 0, s.err
}
func (s stubStore) ListUnused(context.Context) (synccloud.UnusedList, error) {
	return synccloud.UnusedList{}, s.err
}
func (s stubStore) DeleteUnused(context.Context, []synccloud.UnusedRef) (synccloud.UnusedDelete, error) {
	return synccloud.UnusedDelete{}, s.err
}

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

	signedOut := appcontext.NewFactory(nil, &integrations.Integrations{CloudAccount: stubSession{}, CloudStore: stubStore{err: synccloud.ErrSession}}, appcontext.Config{})
	_, err = NewCheckStorageUsecase(signedOut).Execute(context.Background(), CheckStorageInput{})
	require.True(t, err.IsBasedOn(mappings.AccountSessionRequiredError))

	invalid := appcontext.NewFactory(nil, &integrations.Integrations{CloudAccount: stubSession{err: cloudaccount.ErrSettings}}, appcontext.Config{})
	_, err = NewStartSignInUsecase(invalid).Execute(context.Background(), StartSignInInput{})
	require.True(t, err.IsBasedOn(mappings.AccountSettingsInvalidError))

	endpoints := appcontext.NewFactory(nil, &integrations.Integrations{CloudAccount: stubSession{}}, appcontext.Config{})
	_, err = NewSetEndpointsUsecase(endpoints).Execute(context.Background(), SetEndpointsInput{CoreURL: "http://app.dotnote.localhost/link"})
	require.True(t, err.IsBasedOn(mappings.AccountSettingsInvalidError))
	_, err = NewSetEndpointsUsecase(endpoints).Execute(context.Background(), SetEndpointsInput{CoreURL: "https://core.example/config"})
	require.True(t, err.IsBasedOn(mappings.AccountSettingsInvalidError))
	saved, err := NewSetEndpointsUsecase(endpoints).Execute(context.Background(), SetEndpointsInput{CoreURL: "https://core.example/"})
	require.Nil(t, err)
	require.Equal(t, "https://core.example", saved.Data.CoreURL)
	restored, err := NewSetEndpointsUsecase(endpoints).Execute(context.Background(), SetEndpointsInput{})
	require.Nil(t, err)
	require.Equal(t, domain.DefaultCoreURL, restored.Data.CoreURL)
}
