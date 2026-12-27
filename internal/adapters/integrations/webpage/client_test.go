package webpage

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/dns/dnsmessage"
)

func TestPublicAddress(t *testing.T) {
	blocked := []string{
		"0.0.0.0", "0.1.2.3", "10.0.0.1", "100.64.0.1", "100.127.255.255", "127.0.0.1", "127.9.9.9",
		"169.254.169.254", "172.16.0.1", "172.31.255.255", "192.168.1.1", "198.18.0.1", "224.0.0.1",
		"239.255.255.250", "240.0.0.1", "255.255.255.255",
		"::", "::1", "::ffff:127.0.0.1", "::ffff:10.0.0.1", "::ffff:169.254.169.254", "::ffff:0.0.0.0",
		"::127.0.0.1", "64:ff9b::a00:1", "100::1", "2001::1", "2001:db8::1", "2002:7f00:1::",
		"3fff::1", "fc00::1", "fd12:3456::1", "fe80::1", "fe80::1%eth0", "fec0::1", "ff02::1", "5f00::1",
	}
	for _, value := range blocked {
		t.Run("blocks "+value, func(t *testing.T) {
			assert.False(t, publicAddress(netip.MustParseAddr(value)))
		})
	}
	for _, value := range []string{"1.1.1.1", "93.184.216.34", "100.63.255.255", "100.128.0.1", "172.32.0.1", "2606:4700:4700::1111", "2a00:1450::1", "::ffff:1.1.1.1"} {
		t.Run("allows "+value, func(t *testing.T) {
			assert.True(t, publicAddress(netip.MustParseAddr(value)))
		})
	}
	assert.False(t, publicAddress(netip.Addr{}))
}

func serve(t *testing.T, handler http.HandlerFunc) (*httptest.Server, netip.AddrPort) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server, netip.MustParseAddrPort(server.Listener.Addr().String())
}

func only(allowed ...netip.AddrPort) func(netip.AddrPort) bool {
	return func(target netip.AddrPort) bool {
		for _, address := range allowed {
			if address == target {
				return true
			}
		}
		return false
	}
}

func page(contentType, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		_, _ = w.Write([]byte(body))
	}
}

func TestDefaultClientNeverConnectsToLoopback(t *testing.T) {
	var reached atomic.Int32
	server, address := serve(t, func(http.ResponseWriter, *http.Request) { reached.Add(1) })
	for name, target := range map[string]string{
		"when it is an address":          server.URL,
		"when a name resolves to it":     "http://localhost:" + portOf(address),
		"when it is mapped into IPv6":    "http://[::ffff:127.0.0.1]:" + portOf(address),
		"when it is the unspecified one": "http://0.0.0.0:" + portOf(address),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := NewClient(Options{}).Title(context.Background(), target)
			assert.ErrorIs(t, err, ErrBlockedAddress)
		})
	}
	assert.Zero(t, reached.Load())
}

func portOf(address netip.AddrPort) string {
	_, port, _ := net.SplitHostPort(address.String())
	return port
}

func TestRedirectToAPrivateAddressIsRejected(t *testing.T) {
	var reached atomic.Int32
	private, _ := serve(t, func(http.ResponseWriter, *http.Request) { reached.Add(1) })
	public, address := serve(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, private.URL+"/secret", http.StatusFound)
	})
	_, err := NewClient(Options{Allow: only(address)}).Title(context.Background(), public.URL)
	assert.ErrorIs(t, err, ErrBlockedAddress)
	assert.Zero(t, reached.Load())
}

func fakeDNS(t *testing.T, answer [4]byte) *net.Resolver {
	t.Helper()
	listener, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		buffer := make([]byte, 512)
		for {
			n, from, err := listener.ReadFrom(buffer)
			if err != nil {
				return
			}
			var query dnsmessage.Message
			if query.Unpack(buffer[:n]) != nil || len(query.Questions) == 0 {
				continue
			}
			reply := dnsmessage.Message{Header: dnsmessage.Header{ID: query.ID, Response: true, Authoritative: true}, Questions: query.Questions}
			if query.Questions[0].Type == dnsmessage.TypeA {
				reply.Answers = []dnsmessage.Resource{{
					Header: dnsmessage.ResourceHeader{Name: query.Questions[0].Name, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET, TTL: 1},
					Body:   &dnsmessage.AResource{A: answer},
				}}
			}
			packed, err := reply.Pack()
			if err == nil {
				_, _ = listener.WriteTo(packed, from)
			}
		}
	}()
	return &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "udp", listener.LocalAddr().String())
	}}
}

func TestPublicNameResolvingToAPrivateAddressIsRejected(t *testing.T) {
	for name, answer := range map[string][4]byte{
		"private":    {10, 0, 0, 1},
		"link local": {169, 254, 169, 254},
		"CGNAT":      {100, 64, 0, 1},
		"multicast":  {224, 0, 0, 251},
	} {
		t.Run(name, func(t *testing.T) {
			client := NewClient(Options{Resolver: fakeDNS(t, answer), Timeout: 2 * time.Second})
			_, err := client.Title(context.Background(), "http://looks-public.example/")
			assert.ErrorIs(t, err, ErrBlockedAddress)
		})
	}
}

func TestEveryConnectionIsCheckedAgain(t *testing.T) {
	var checks atomic.Int32
	server, address := serve(t, page("text/html", "<title>x</title>"))
	client := NewClient(Options{Allow: func(netip.AddrPort) bool { return checks.Add(1) == 1 }})
	_, err := client.Title(context.Background(), server.URL)
	require.NoError(t, err)
	_, err = client.Title(context.Background(), "http://"+address.String())
	assert.ErrorIs(t, err, ErrBlockedAddress)
}

func TestLimits(t *testing.T) {
	context := context.Background()
	t.Run("time", func(t *testing.T) {
		release := make(chan struct{})
		server, address := serve(t, func(http.ResponseWriter, *http.Request) { <-release })
		defer close(release)
		_, err := NewClient(Options{Allow: only(address), Timeout: 100 * time.Millisecond}).Title(context, server.URL)
		assert.ErrorIs(t, err, ErrUnreachable)
	})
	t.Run("file size", func(t *testing.T) {
		server, address := serve(t, page("text/plain", strings.Repeat("a", maxBytes+1)))
		_, err := NewClient(Options{Allow: only(address)}).File(context, server.URL)
		assert.ErrorIs(t, err, ErrTooLarge)
	})
	t.Run("file of exactly the limit", func(t *testing.T) {
		server, address := serve(t, page("text/plain", strings.Repeat("a", maxBytes)))
		content, err := NewClient(Options{Allow: only(address)}).File(context, server.URL)
		require.NoError(t, err)
		assert.Len(t, content, maxBytes)
	})
	t.Run("title beyond the size limit", func(t *testing.T) {
		server, address := serve(t, page("text/html", strings.Repeat(" ", maxBytes)+"<title>late</title>"))
		title, err := NewClient(Options{Allow: only(address)}).Title(context, server.URL)
		require.NoError(t, err)
		assert.Empty(t, title)
	})
	for name, tc := range map[string]struct {
		redirects int
		want      error
	}{"five redirects": {5, nil}, "six redirects": {6, ErrUnreachable}} {
		t.Run(name, func(t *testing.T) {
			var seen atomic.Int32
			server, address := serve(t, func(w http.ResponseWriter, r *http.Request) {
				if int(seen.Add(1)) <= tc.redirects {
					assert.Empty(t, r.Header.Get("Referer"))
					http.Redirect(w, r, "/next", http.StatusFound)
					return
				}
				page("text/html", "<title>end</title>")(w, r)
			})
			_, err := NewClient(Options{Allow: only(address)}).Title(context, server.URL)
			assert.True(t, errors.Is(err, tc.want), "%v", err)
		})
	}
}

func TestTitle(t *testing.T) {
	for name, tc := range map[string]struct{ contentType, body, want string }{
		"when it is UTF-8":              {"text/html; charset=utf-8", "<html><head><title>Guía &amp; más [v2]</title></head></html>", "Guía & más [v2]"},
		"when the header names Latin-1": {"text/html; charset=iso-8859-1", "<title>Gu\xeda</title>", "Guía"},
		"when a meta names the charset": {"text/html", "<meta charset=\"windows-1252\"><title>\x93a\x94</title>", "“a”"},
		"when it is Shift_JIS":          {"text/html; charset=shift_jis", "<title>\x93\xfa\x96\x7b</title>", "日本"},
		"when a drawing has a title":    {"text/html", "<svg><title>icon</title></svg><title>page</title>", "page"},
		"when the title has markup":     {"text/html", "<title><b>x</b></title>", "<b>x</b>"},
		"when there is no title":        {"text/html", "<p>x</p>", ""},
		"when it is not HTML":           {"application/json", "<title>x</title>", ""},
	} {
		t.Run(name, func(t *testing.T) {
			server, address := serve(t, page(tc.contentType, tc.body))
			got, err := NewClient(Options{Allow: only(address)}).Title(context.Background(), server.URL)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestRequestsCarryNoCredentials(t *testing.T) {
	server, address := serve(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Empty(t, r.Header.Get("Authorization"))
		assert.Empty(t, r.Header.Get("Cookie"))
		if r.URL.Path == "/" {
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "1"})
			http.Redirect(w, r, "/file", http.StatusFound)
		}
	})
	_, err := NewClient(Options{Allow: only(address)}).File(context.Background(), server.URL+"/")
	assert.NoError(t, err)
}

func TestErrorsNeverCarryTheAddress(t *testing.T) {
	server, address := serve(t, http.NotFound)
	client := NewClient(Options{Allow: only(address)})
	for name, tc := range map[string]struct {
		address string
		want    error
	}{
		"not found":      {server.URL + "/private-path?token=1", ErrNotFound},
		"unreachable":    {"http://no-such-host.invalid/private-path", ErrUnreachable},
		"credentials":    {"http://user:secret@example.com/", ErrInvalidAddress},
		"another scheme": {"file:///etc/passwd", ErrInvalidAddress},
		"not an address": {"http://[", ErrInvalidAddress},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := client.File(context.Background(), tc.address)
			assert.Equal(t, tc.want, err)
		})
	}
}

func TestEnvironmentProxyIsIgnored(t *testing.T) {
	var proxied atomic.Int32
	proxy, _ := serve(t, func(http.ResponseWriter, *http.Request) { proxied.Add(1) })
	t.Setenv("HTTP_PROXY", proxy.URL)
	transport := NewClient(Options{}).(*client).http.Transport.(*http.Transport)
	assert.Nil(t, transport.Proxy)
	assert.Zero(t, proxied.Load())
}
