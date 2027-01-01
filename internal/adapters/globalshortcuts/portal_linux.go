//go:build !android && !ios

package globalshortcuts

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

type portalShortcut struct {
	ID      string
	Options map[string]dbus.Variant
}

func (s *Service) connect(ctx context.Context) (*dbus.Conn, error) {
	address := os.Getenv("DBUS_SESSION_BUS_ADDRESS")
	if strings.TrimSpace(address) == "" {
		return nil, errors.New("no session bus")
	}
	type result struct {
		conn *dbus.Conn
		err  error
	}
	ch := make(chan result, 1)
	go func() {
		conn, err := dbus.SessionBusPrivate()
		if err == nil {
			if err = conn.Auth(nil); err == nil {
				if err = conn.Hello(); err != nil {
					conn.Close()
				}
			} else {
				conn.Close()
			}
		}
		ch <- result{conn: conn, err: err}
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case res := <-ch:
		return res.conn, res.err
	}
}

func (s *Service) checkPortal(ctx context.Context, conn *dbus.Conn) (bool, error) {
	call := conn.BusObject().CallWithContext(ctx, "org.freedesktop.DBus.NameHasOwner", 0, "org.freedesktop.portal.Desktop")
	if call.Err != nil {
		return false, call.Err
	}
	var owned bool
	if err := call.Store(&owned); err != nil || !owned {
		return false, errors.New("portal not running")
	}
	var version dbus.Variant
	if err := conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop").
		CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0,
			"org.freedesktop.portal.GlobalShortcuts", "version").Store(&version); err != nil {
		return false, err
	}
	return true, nil
}

func (s *Service) waitRequestResponse(ctx context.Context, conn *dbus.Conn, requestPath dbus.ObjectPath, signalCh chan *dbus.Signal) (map[string]dbus.Variant, error) {
	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-deadline.C:
			return nil, errors.New("portal request timed out")
		case sig, ok := <-signalCh:
			if !ok {
				return nil, errors.New("portal signal channel closed")
			}
			if sig.Name != "org.freedesktop.portal.Request.Response" || sig.Path != requestPath {
				continue
			}
			if len(sig.Body) < 2 {
				return nil, errors.New("invalid portal response")
			}
			code, _ := sig.Body[0].(uint32)
			if code != 0 {
				return nil, fmt.Errorf("portal request cancelled or denied (%d)", code)
			}
			results, _ := sig.Body[1].(map[string]dbus.Variant)
			return results, nil
		}
	}
}

func (s *Service) requestToken(prefix string) string {
	return fmt.Sprintf("dotnote_%s_%d", prefix, time.Now().UnixNano())
}

func (s *Service) listen(conn *dbus.Conn, ch chan *dbus.Signal, session dbus.ObjectPath) {
	for sig := range ch {
		if sig.Name != "org.freedesktop.portal.GlobalShortcuts.Activated" || len(sig.Body) < 2 {
			continue
		}
		if handle, ok := sig.Body[0].(dbus.ObjectPath); ok && handle != session {
			continue
		}
		id, _ := sig.Body[1].(string)
		s.mu.Lock()
		show, quick := s.onShow, s.onQuick
		s.mu.Unlock()
		switch id {
		case "show-hide":
			if show != nil {
				show()
			}
		case "quick-note":
			if quick != nil {
				quick()
			}
		}
	}
}
