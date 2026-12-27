package webpage

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"syscall"
	"time"
)

//go:generate mockgen -source=client.go -destination=mocks/client_mock.go -package=mocks

const (
	requestTimeout = 8 * time.Second
	maxRedirects   = 5
	maxBytes       = 1 << 20
	userAgent      = "Dotnote"
)

var (
	ErrInvalidAddress = errors.New("web address not allowed")
	ErrBlockedAddress = errors.New("web address resolves to a local or private network")
	ErrUnreachable    = errors.New("web page unreachable")
	ErrNotFound       = errors.New("web page not found")
	ErrTooLarge       = errors.New("web response too large")
)

type (
	Client interface {
		Title(ctx context.Context, address string) (string, error)
		File(ctx context.Context, address string) ([]byte, error)
	}

	Options struct {
		Allow    func(netip.AddrPort) bool
		Resolver *net.Resolver
		Timeout  time.Duration
	}

	client struct {
		http *http.Client
	}
)

func NewClient(options Options) Client {
	if options.Allow == nil {
		options.Allow = func(target netip.AddrPort) bool { return publicAddress(target.Addr()) }
	}
	if options.Timeout <= 0 {
		options.Timeout = requestTimeout
	}
	dialer := &net.Dialer{
		Resolver: options.Resolver,
		Control: func(_, resolved string, _ syscall.RawConn) error {
			target, err := netip.ParseAddrPort(resolved)
			if err != nil || !options.Allow(target) {
				return ErrBlockedAddress
			}
			return nil
		},
	}
	return &client{http: &http.Client{
		Timeout: options.Timeout,
		Transport: &http.Transport{
			Proxy:               nil,
			DialContext:         dialer.DialContext,
			DisableKeepAlives:   true,
			ForceAttemptHTTP2:   true,
			TLSHandshakeTimeout: options.Timeout,
		},
		CheckRedirect: checkRedirect,
	}}
}

func allowedURL(address *url.URL) bool {
	return (address.Scheme == "http" || address.Scheme == "https") && address.Hostname() != "" && address.User == nil
}

func checkRedirect(request *http.Request, via []*http.Request) error {
	if len(via) > maxRedirects {
		return ErrUnreachable
	}
	if !allowedURL(request.URL) {
		return ErrInvalidAddress
	}
	request.Header.Del("Referer")
	return nil
}

func (c *client) get(ctx context.Context, address, accept string) (*http.Response, error) {
	parsed, err := url.Parse(address)
	if err != nil || !allowedURL(parsed) {
		return nil, ErrInvalidAddress
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return nil, ErrInvalidAddress
	}
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", accept)
	response, err := c.http.Do(request)
	if err != nil {
		return nil, sanitized(err)
	}
	if response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusMultipleChoices {
		return response, nil
	}
	_ = response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	return nil, ErrUnreachable
}

func sanitized(err error) error {
	for _, known := range []error{ErrBlockedAddress, ErrInvalidAddress} {
		if errors.Is(err, known) {
			return known
		}
	}
	return ErrUnreachable
}

func (c *client) File(ctx context.Context, address string) ([]byte, error) {
	response, err := c.get(ctx, address, "text/plain, */*")
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	content, err := io.ReadAll(io.LimitReader(response.Body, maxBytes+1))
	if err != nil {
		return nil, ErrUnreachable
	}
	if len(content) > maxBytes {
		return nil, ErrTooLarge
	}
	return content, nil
}
