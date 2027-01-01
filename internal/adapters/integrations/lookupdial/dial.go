package lookupdial

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync"
	"time"
)

const stallLimit = 2 * time.Second

var (
	installOnce sync.Once
	cacheMu     sync.Mutex
	cache       = map[string][]net.IPAddr{}
	dialMu      sync.RWMutex
	dialHost    = dialHostAddress
	dialTCP     = dialAddress
)

func currentDialHost() func(context.Context, string, string) (net.Conn, error) {
	dialMu.RLock()
	defer dialMu.RUnlock()
	return dialHost
}

func currentDialTCP() func(context.Context, string, string) (net.Conn, error) {
	dialMu.RLock()
	defer dialMu.RUnlock()
	return dialTCP
}

func InstallDefault() {
	installOnce.Do(func() {
		transport, ok := http.DefaultTransport.(*http.Transport)
		if !ok {
			return
		}
		cloned := transport.Clone()
		cloned.DialContext = DialContext
		http.DefaultTransport = cloned
	})
}

func DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil || net.ParseIP(host) != nil {
		return currentDialTCP()(ctx, network, address)
	}
	fallback := cached(host)
	if len(fallback) == 0 {
		conn, dialErr := currentDialHost()(ctx, network, address)
		if dialErr == nil {
			rememberConn(host, conn)
		}
		return conn, dialErr
	}
	done := make(chan dialOutcome, 1)
	dialCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		conn, dialErr := currentDialHost()(dialCtx, network, address)
		done <- dialOutcome{conn: conn, err: dialErr}
	}()
	timer := time.NewTimer(stallLimit)
	defer timer.Stop()
	select {
	case got := <-done:
		if got.err == nil {
			rememberConn(host, got.conn)
			return got.conn, nil
		}
		if dnsFailed(got.err) {
			return dialFallback(ctx, network, host, port, fallback)
		}
		return nil, got.err
	case <-timer.C:
		closeLater(done)
		return dialFallback(ctx, network, host, port, fallback)
	case <-ctx.Done():
		closeLater(done)
		return nil, ctx.Err()
	}
}

type dialOutcome struct {
	conn net.Conn
	err  error
}

func closeLater(done <-chan dialOutcome) {
	go func() {
		got := <-done
		if got.conn != nil {
			_ = got.conn.Close()
		}
	}()
}

func dialFallback(ctx context.Context, network, host, port string, ips []net.IPAddr) (net.Conn, error) {
	var last error
	for _, ip := range ips {
		if !matches(network, ip.IP) {
			continue
		}
		conn, err := currentDialTCP()(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
		last = err
	}
	if last == nil {
		last = &net.AddrError{Err: "no suitable address", Addr: net.JoinHostPort(host, port)}
	}
	return nil, last
}

func dialHostAddress(ctx context.Context, network, address string) (net.Conn, error) {
	dialer := net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
	return dialer.DialContext(ctx, network, address)
}

func dialAddress(ctx context.Context, network, address string) (net.Conn, error) {
	dialer := net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
	return dialer.DialContext(ctx, network, address)
}

func dnsFailed(err error) bool {
	var dns *net.DNSError
	return errors.As(err, &dns)
}

func rememberConn(host string, conn net.Conn) {
	remote, ok := conn.RemoteAddr().(*net.TCPAddr)
	if !ok || remote.IP == nil {
		return
	}
	remember(host, []net.IPAddr{{IP: append(net.IP(nil), remote.IP...)}})
}

func remember(host string, ips []net.IPAddr) {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	cache[host] = append([]net.IPAddr(nil), ips...)
}

func cached(host string) []net.IPAddr {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	return append([]net.IPAddr(nil), cache[host]...)
}

func matches(network string, ip net.IP) bool {
	if network == "tcp4" {
		return ip.To4() != nil
	}
	if network == "tcp6" {
		return ip.To4() == nil
	}
	return true
}
