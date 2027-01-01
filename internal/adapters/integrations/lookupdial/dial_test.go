package lookupdial

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func replaceDial(host func(context.Context, string, string) (net.Conn, error)) func() {
	dialMu.Lock()
	previousHost, previousTCP := dialHost, dialTCP
	dialHost = host
	dialMu.Unlock()
	return func() {
		dialMu.Lock()
		dialHost, dialTCP = previousHost, previousTCP
		dialMu.Unlock()
	}
}

func serveOnce(t *testing.T, listener net.Listener, body string) <-chan struct{} {
	t.Helper()
	done := make(chan struct{})
	go func() {
		conn, err := listener.Accept()
		if err == nil {
			if body != "" {
				_, _ = io.WriteString(conn, body)
			}
			_ = conn.Close()
		}
		close(done)
	}()
	return done
}

func TestDialContextUsesCachedAddressWhenLookupFails(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	done := serveOnce(t, listener, "ok")
	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	restore := replaceDial(func(context.Context, string, string) (net.Conn, error) {
		return nil, &net.DNSError{Err: "no such host", Name: "cached.test", IsNotFound: true}
	})
	defer restore()
	remember("cached.test", []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	conn, err := DialContext(ctx, "tcp", net.JoinHostPort("cached.test", port))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	buf := make([]byte, 2)
	if _, err := io.ReadFull(conn, buf); err != nil || string(buf) != "ok" {
		t.Fatalf("read %q %v", buf, err)
	}
	<-done
}

func TestDialContextFallsBackWhenLookupStalls(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	done := serveOnce(t, listener, "")
	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	release := make(chan struct{})
	restore := replaceDial(func(ctx context.Context, _, _ string) (net.Conn, error) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-release:
			return nil, errors.New("network access blocked")
		}
	})
	defer restore()
	defer close(release)
	remember("stalled.test", []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	started := time.Now()
	conn, err := DialContext(ctx, "tcp", net.JoinHostPort("stalled.test", port))
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	if time.Since(started) > 4*time.Second {
		t.Fatal("stalled lookup did not fall back to the cached address")
	}
	<-done
}

func TestDialContextCachesSuccessfulLookup(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		for {
			conn, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}
			_ = conn.Close()
		}
	}()
	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	restore := replaceDial(func(ctx context.Context, network, address string) (net.Conn, error) {
		calls++
		if calls == 1 {
			return dialAddress(ctx, network, net.JoinHostPort("127.0.0.1", port))
		}
		return nil, &net.DNSError{Err: "no such host", Name: "fresh.test", IsNotFound: true}
	})
	defer restore()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	address := net.JoinHostPort("fresh.test", port)
	conn, err := DialContext(ctx, "tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	conn, err = DialContext(ctx, "tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	if calls != 2 {
		t.Fatalf("lookups %d", calls)
	}
}
