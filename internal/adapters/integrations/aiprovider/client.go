package aiprovider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"dotnote/internal/domain"
)

//go:generate mockgen -source=client.go -destination=mocks/client_mock.go -package=mocks

type Purpose int

const (
	PurposeRewrite Purpose = iota
	PurposeTest
	PurposeSuggestion
)

var (
	ErrUnreachable     = errors.New("provider unreachable")
	ErrTimeout         = errors.New("provider timed out")
	ErrAccessRejected  = errors.New("provider rejected access")
	ErrRateLimited     = errors.New("provider rate limit reached")
	ErrModelRejected   = errors.New("provider rejected the model")
	ErrOversized       = errors.New("provider response too large")
	ErrInvalidResponse = errors.New("provider response invalid")
	ErrNoText          = errors.New("provider returned no text")
	ErrTextTooLarge    = errors.New("generated text too large")
	ErrUsageLimit      = errors.New("dotnote ai balance used")
	ErrFreeUsageLimit  = errors.New("dotnote ai free balance used")
	ErrAccountNeeded   = errors.New("dotnote ai needs an account")
	ErrEntitlement     = errors.New("dotnote ai plan required")
	ErrFreeMonthEnded  = errors.New("dotnote ai free month ended")
)

type (
	StatusError struct{ Status int }

	Request struct {
		Provider domain.AIProvider
		Key      string
		System   string
		Prompt   string
		Purpose  Purpose
	}

	Client interface {
		Complete(context.Context, Request) (string, error)
	}

	client struct {
		http      *http.Client
		usageMu   sync.Mutex
		remaining string
		reset     string
	}
)

func (e *StatusError) Error() string { return fmt.Sprintf("provider returned HTTP %d", e.Status) }

func NewClient(base *http.Client) Client {
	if base == nil {
		base = &http.Client{Timeout: 30 * time.Second}
	}
	safe := *base
	safe.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &client{http: &safe}
}

func (c *client) LastUsage() (string, string) {
	c.usageMu.Lock()
	defer c.usageMu.Unlock()
	return c.remaining, c.reset
}

func (c *client) rememberUsage(response *http.Response) {
	c.usageMu.Lock()
	c.remaining = response.Header.Get("X-Dotnote-Usage-Remaining")
	c.reset = response.Header.Get("X-Dotnote-Usage-Reset")
	c.usageMu.Unlock()
}
