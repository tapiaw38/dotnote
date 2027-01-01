package coreapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"dotnote/internal/domain"
)

var (
	ErrUnreachable    = errors.New("dotnote core unreachable")
	ErrUnauthorized   = errors.New("dotnote core rejected the session")
	ErrNotFound       = errors.New("dotnote core profile missing")
	ErrQuota          = errors.New("dotnote cloud storage is full")
	ErrForbidden      = errors.New("dotnote core refused the request")
	ErrFreeMonthEnded = errors.New("dotnote core free month ended")
	ErrExists         = errors.New("dotnote core profile already exists")
	ErrInvalid        = errors.New("dotnote core response invalid")
)

type (
	PresignRequest struct {
		Operation string `json:"operation"`
		ObjectKey string `json:"object_key"`
		SizeBytes int64  `json:"size_bytes,omitempty"`
	}

	Presign struct {
		URL       string
		Method    string
		ObjectKey string
		Headers   map[string]string
	}

	Client interface {
		Config(context.Context, string) (domain.CloudEndpoints, string, error)
		GetProfile(context.Context, string, string) error
		CreateProfile(context.Context, string, string, domain.AccountIdentity) error
		GetAccount(context.Context, string, string) (domain.CloudAccount, error)
		Presign(context.Context, string, string, PresignRequest) (Presign, error)
	}

	client struct{ http *http.Client }
)

func NewClient(base *http.Client) Client {
	if base == nil {
		base = &http.Client{Timeout: 20 * time.Second}
	}
	safe := *base
	safe.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &client{http: &safe}
}

func (c *client) GetProfile(ctx context.Context, baseURL, token string) error {
	return c.call(ctx, http.MethodGet, baseURL+"/profile", token, nil, nil)
}

func (c *client) CreateProfile(ctx context.Context, baseURL, token string, identity domain.AccountIdentity) error {
	body := map[string]string{"email": identity.Email, "name": identity.DisplayName()}
	err := c.call(ctx, http.MethodPost, baseURL+"/profile", token, body, nil)
	if errors.Is(err, ErrExists) {
		return nil
	}
	return err
}
