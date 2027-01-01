package authapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"dotnote/internal/domain"
)

var (
	ErrUnreachable     = errors.New("sign-in service unreachable")
	ErrSessionRejected = errors.New("sign-in session rejected")
	ErrInvalidResponse = errors.New("sign-in response invalid")
	ErrDeviceExpired   = errors.New("device sign-in code expired")
	ErrDeviceUnknown   = errors.New("device sign-in code unknown")
)

type (
	Tokens struct {
		Access  string
		Refresh string
	}

	DeviceStart struct {
		DeviceCode string
		UserCode   string
		ExpiresIn  int
		Interval   int
	}

	Client interface {
		StartDevice(context.Context, string, string) (DeviceStart, error)
		PollDevice(context.Context, string, string) (bool, Tokens, domain.AccountIdentity, error)
		Refresh(context.Context, string, string) (Tokens, domain.AccountIdentity, error)
		Me(context.Context, string, string) (domain.AccountIdentity, error)
	}

	client struct{ http *http.Client }

	userJSON struct {
		ID        string `json:"id"`
		Username  string `json:"username"`
		Email     string `json:"email"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}

	sessionJSON struct {
		Data         userJSON `json:"data"`
		Token        string   `json:"token"`
		RefreshToken string   `json:"refresh_token"`
	}

	errorJSON struct {
		Code string `json:"code"`
	}
)

func NewClient(base *http.Client) Client {
	if base == nil {
		base = &http.Client{Timeout: 20 * time.Second}
	}
	safe := *base
	safe.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &client{http: &safe}
}

func (u userJSON) identity() domain.AccountIdentity {
	id := u.Username
	if id == "" {
		id = u.ID
	}
	name := u.FirstName
	if u.LastName != "" {
		if name != "" {
			name += " "
		}
		name += u.LastName
	}
	return domain.AccountIdentity{ID: id, Email: u.Email, Name: name}
}
