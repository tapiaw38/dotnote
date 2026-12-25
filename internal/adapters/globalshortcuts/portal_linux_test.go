package globalshortcuts

import (
	"bufio"
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

const (
	portalName = "org.freedesktop.portal.Desktop"
	portalPath = dbus.ObjectPath("/org/freedesktop/portal/desktop")
	shortcuts  = "org.freedesktop.portal.GlobalShortcuts"
)

type fakePortal struct {
	conn  *dbus.Conn
	code  uint32
	bound chan []portalShortcut
}

func (p *fakePortal) respond(path dbus.ObjectPath, results map[string]dbus.Variant) {
	_ = p.conn.Emit(path, "org.freedesktop.portal.Request.Response", p.code, results)
}

func (p *fakePortal) CreateSession(map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
	request := dbus.ObjectPath("/request/create")
	go p.respond(request, map[string]dbus.Variant{"session_handle": dbus.MakeVariant("/session/dotnote")})
	return request, nil
}

func (p *fakePortal) BindShortcuts(_ dbus.ObjectPath, list []portalShortcut, _ string, _ map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
	request := dbus.ObjectPath("/request/bind")
	p.bound <- list
	go p.respond(request, map[string]dbus.Variant{})
	return request, nil
}

func privateBus(t *testing.T, code uint32) *fakePortal {
	t.Helper()
	daemon, err := exec.LookPath("dbus-daemon")
	if err != nil {
		t.Skip("dbus-daemon is not installed")
	}
	command := exec.Command(daemon, "--session", "--nofork", "--print-address", "--address=unix:tmpdir="+t.TempDir())
	output, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = command.Process.Kill(); _ = command.Wait() })
	address, err := bufio.NewReader(output).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", strings.TrimSpace(address))
	conn, err := dbus.Connect(strings.TrimSpace(address))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	portal := &fakePortal{conn: conn, code: code, bound: make(chan []portalShortcut, 1)}
	if err := conn.Export(portal, portalPath, shortcuts); err != nil {
		t.Fatal(err)
	}
	if _, err := prop.Export(conn, portalPath, prop.Map{shortcuts: {"version": {Value: uint32(1)}}}); err != nil {
		t.Fatal(err)
	}
	if reply, err := conn.RequestName(portalName, dbus.NameFlagDoNotQueue); err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		t.Fatal(reply, err)
	}
	return portal
}

func TestRegisterAndActivateThroughASimulatedPortal(t *testing.T) {
	portal := privateBus(t, 0)
	service := New("/tmp/profile")
	defer service.Close()
	shown, quick := make(chan struct{}, 2), make(chan struct{}, 2)
	service.SetHandlers(func() { shown <- struct{}{} }, func() { quick <- struct{}{} })
	status, err := service.Register(context.Background(), "", "")
	if err != nil || !status.Available {
		t.Fatalf("status %+v %v", status, err)
	}
	list := <-portal.bound
	if len(list) != 2 || list[0].ID != "show-hide" || list[1].ID != "quick-note" || list[0].Options["preferred_trigger"].Value() != "<Super><Shift>d" {
		t.Fatalf("bound %+v", list)
	}
	activate := func(session, id string) {
		if err := portal.conn.Emit(portalPath, shortcuts+".Activated", dbus.ObjectPath(session), id, uint64(1), map[string]dbus.Variant{}); err != nil {
			t.Fatal(err)
		}
	}
	activate("/session/other", "quick-note")
	activate("/session/dotnote", "show-hide")
	activate("/session/dotnote", "quick-note")
	for name, ch := range map[string]chan struct{}{"show-hide": shown, "quick-note": quick} {
		select {
		case <-ch:
		case <-time.After(2 * time.Second):
			t.Fatalf("%s not delivered", name)
		}
	}
	select {
	case <-quick:
		t.Fatal("another session's shortcut ran")
	case <-time.After(100 * time.Millisecond):
	}
}

func TestDeniedRegistrationFallsBackToCommands(t *testing.T) {
	privateBus(t, 1)
	service := New("/tmp/profile")
	defer service.Close()
	status, err := service.Register(context.Background(), "", "")
	if err != nil || status.Available || !strings.Contains(status.QuickNoteCommand, "--quick-note") {
		t.Fatalf("status %+v %v", status, err)
	}
}
