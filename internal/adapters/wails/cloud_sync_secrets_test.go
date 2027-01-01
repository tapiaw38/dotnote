package wailsadapter

import (
	"context"
	"errors"
	"testing"

	"dotnote/internal/domain"
)

type syncSessionStub struct {
	id     string
	signed bool
	err    error
}

func (s *syncSessionStub) StartSignIn(context.Context) (domain.DeviceChallenge, error) {
	return domain.DeviceChallenge{}, nil
}
func (s *syncSessionStub) PollSignIn(context.Context) (domain.AccountIdentity, bool, error) {
	return domain.AccountIdentity{}, false, nil
}
func (s *syncSessionStub) CancelSignIn()  {}
func (s *syncSessionStub) SignOut() error { return nil }
func (s *syncSessionStub) Current() (domain.AccountIdentity, bool) {
	return domain.AccountIdentity{ID: s.id}, s.signed
}
func (s *syncSessionStub) AccessToken(context.Context) (string, error) { return "", s.err }
func (s *syncSessionStub) Endpoints() domain.CloudEndpoints            { return domain.CloudEndpoints{} }
func (s *syncSessionStub) SetEndpoints(domain.CloudEndpoints) error    { return nil }
func (s *syncSessionStub) Account(context.Context) (domain.CloudAccount, error) {
	return domain.CloudAccount{}, s.err
}
func (s *syncSessionStub) ChatCompletionsURL() string { return "" }
func (s *syncSessionStub) SignedIn() bool             { return s.signed }

func TestSyncSessionTracksAccountAndNetworkErrors(t *testing.T) {
	stub := &syncSessionStub{id: "first", signed: true}
	session := syncSession{session: stub}
	id, err := session.CurrentUserID(context.Background())
	if err != nil || id != "first" {
		t.Fatal(id, err)
	}
	stub.id = "second"
	id, err = session.CurrentUserID(context.Background())
	if err != nil || id != "second" {
		t.Fatal(id, err)
	}
	offline := errors.New("offline")
	stub.id = ""
	stub.err = offline
	if _, err = session.CurrentUserID(context.Background()); !errors.Is(err, offline) {
		t.Fatal(err)
	}
	stub.signed = false
	if _, err = session.CurrentUserID(context.Background()); err == nil {
		t.Fatal("signed-out accepted")
	}
}
