package globalshortcuts

import (
	"context"
	"strings"
	"testing"
)

func TestFallbackWithoutPortalShowsCommands(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/tmp/dotnote-no-such-bus")
	svc := New("/tmp/dotnote-profile")
	defer svc.Close()
	svc.SetHandlers(func() {}, func() {})
	status, err := svc.Register(context.Background(), "<Super><Shift>d", "<Super><Shift>n")
	if err != nil {
		t.Fatalf("Register error: %v", err)
	}
	if status.Available {
		t.Fatal("portal reported available without a session bus")
	}
	if !strings.Contains(status.QuickNoteCommand, "dotnote --quick-note") {
		t.Fatalf("fallback command = %q", status.QuickNoteCommand)
	}
	if !strings.Contains(status.ShowHideCommand, "dotnote --toggle-window") {
		t.Fatalf("fallback command = %q", status.ShowHideCommand)
	}
}
