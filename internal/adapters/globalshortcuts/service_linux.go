package globalshortcuts

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

type portalShortcut struct {
	ID      string
	Options map[string]dbus.Variant
}

type Service struct {
	mu       sync.Mutex
	profile  string
	conn     *dbus.Conn
	session  dbus.ObjectPath
	status   Status
	onShow   func()
	onQuick  func()
	closed   bool
	signalCh chan *dbus.Signal
}

func New(profile string) *Service {
	return &Service{profile: profile, status: fallbackStatus(profile, "System-wide shortcuts are unavailable on this desktop. Bind the dotnote command in your desktop settings.")}
}

func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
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

func (s *Service) Register(ctx context.Context, showHide, quickNote string) (Status, error) {
	s.mu.Lock()
	profile := s.profile
	s.mu.Unlock()
	if strings.TrimSpace(showHide) == "" {
		showHide = "<Super><Shift>d"
	}
	if strings.TrimSpace(quickNote) == "" {
		quickNote = "<Super><Shift>n"
	}
	conn, err := s.connect(ctx)
	if err != nil {
		return s.fail("System-wide shortcuts are unavailable on this desktop. Bind the dotnote command in your desktop settings."), nil
	}
	if ok, err := s.checkPortal(ctx, conn); err != nil || !ok {
		conn.Close()
		return s.fail("System-wide shortcuts are unavailable on this desktop. Bind the dotnote command in your desktop settings."), nil
	}
	signalCh := make(chan *dbus.Signal, 32)
	conn.Signal(signalCh)
	if err := conn.AddMatchSignal(
		dbus.WithMatchInterface("org.freedesktop.portal.Request"),
		dbus.WithMatchMember("Response"),
	); err != nil {
		conn.Close()
		return s.fail("System-wide shortcuts could not be registered."), nil
	}
	if err := conn.AddMatchSignal(
		dbus.WithMatchInterface("org.freedesktop.portal.GlobalShortcuts"),
		dbus.WithMatchMember("Activated"),
	); err != nil {
		conn.Close()
		return s.fail("System-wide shortcuts could not be registered."), nil
	}
	portal := conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop")
	createOptions := map[string]dbus.Variant{
		"handle_token":         dbus.MakeVariant(s.requestToken("create")),
		"session_handle_token": dbus.MakeVariant(s.requestToken("session")),
	}
	var createRequest dbus.ObjectPath
	if err := portal.CallWithContext(ctx, "org.freedesktop.portal.GlobalShortcuts.CreateSession", 0, createOptions).Store(&createRequest); err != nil {
		conn.Close()
		return s.fail("System-wide shortcuts could not be registered."), nil
	}
	results, err := s.waitRequestResponse(ctx, conn, createRequest, signalCh)
	if err != nil {
		conn.Close()
		return s.fail("System-wide shortcuts could not be registered."), nil
	}
	sessionVariant, ok := results["session_handle"]
	if !ok {
		conn.Close()
		return s.fail("System-wide shortcuts could not be registered."), nil
	}
	sessionHandle := dbus.ObjectPath(fmt.Sprint(sessionVariant.Value()))
	shortcuts := []portalShortcut{
		{ID: "show-hide", Options: map[string]dbus.Variant{
			"description":       dbus.MakeVariant("Show or hide Dotnote"),
			"preferred_trigger": dbus.MakeVariant(showHide),
		}},
		{ID: "quick-note", Options: map[string]dbus.Variant{
			"description":       dbus.MakeVariant("Create a quick note in Dotnote"),
			"preferred_trigger": dbus.MakeVariant(quickNote),
		}},
	}
	bindOptions := map[string]dbus.Variant{"handle_token": dbus.MakeVariant(s.requestToken("bind"))}
	var bindRequest dbus.ObjectPath
	if err := portal.CallWithContext(ctx, "org.freedesktop.portal.GlobalShortcuts.BindShortcuts", 0, sessionHandle, shortcuts, "", bindOptions).Store(&bindRequest); err != nil {
		conn.Close()
		return s.fail("System-wide shortcuts could not be registered."), nil
	}
	if _, err := s.waitRequestResponse(ctx, conn, bindRequest, signalCh); err != nil {
		conn.Close()
		return s.fail("System-wide shortcuts could not be registered."), nil
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		conn.Close()
		return fallbackStatus(profile, "System-wide shortcuts are unavailable."), nil
	}
	s.conn = conn
	s.session = sessionHandle
	s.signalCh = signalCh
	s.status = Status{
		Available:        true,
		Message:          "System-wide shortcuts registered through the desktop portal.",
		ShowHideCommand:  "dotnote --toggle-window",
		QuickNoteCommand: "dotnote --quick-note",
		ShowHideAccel:    showHide,
		QuickNoteAccel:   quickNote,
	}
	s.mu.Unlock()
	go s.listen(conn, signalCh, sessionHandle)
	return s.Status(), nil
}

func (s *Service) fail(message string) Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status = fallbackStatus(s.profile, message)
	return s.status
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

func (s *Service) SetHandlers(showHide, quickNote func()) {
	s.mu.Lock()
	s.onShow = showHide
	s.onQuick = quickNote
	s.mu.Unlock()
}

func (s *Service) Close() {
	s.mu.Lock()
	s.closed = true
	conn := s.conn
	s.conn = nil
	ch := s.signalCh
	s.signalCh = nil
	s.mu.Unlock()
	if conn != nil {
		if ch != nil {
			conn.RemoveMatchSignal(dbus.WithMatchInterface("org.freedesktop.portal.Request"))
			conn.RemoveMatchSignal(dbus.WithMatchInterface("org.freedesktop.portal.GlobalShortcuts"))
		}
		_ = conn.Close()
	}
}

func quoteArgument(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}
