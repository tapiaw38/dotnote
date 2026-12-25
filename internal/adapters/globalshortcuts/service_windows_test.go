package globalshortcuts

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func TestParseAccelerator(t *testing.T) {
	tests := map[string]struct {
		value string
		want  hotkey
		bad   bool
	}{
		"when it uses the Windows key": {value: "<Super><Shift>d", want: hotkey{modifiers: modifierWindows | modifierShift, key: 'D'}},
		"when it is the show default":  {value: defaultShowHide, want: hotkey{modifiers: modifierControl | modifierAlt, key: 'D'}},
		"when it is the quick default": {value: defaultQuickNote, want: hotkey{modifiers: modifierControl | modifierAlt, key: 'N'}},
		"when it uses control and alt": {value: " <Control><Alt>7 ", want: hotkey{modifiers: modifierControl | modifierAlt, key: '7'}},
		"when it uses a function key":  {value: "<Primary>F12", want: hotkey{modifiers: modifierControl, key: 0x7B}},
		"when it uses a named key":     {value: "<Ctrl>space", want: hotkey{modifiers: modifierControl, key: 0x20}},
		"when it has no modifier":      {value: "d", bad: true},
		"when it has no key":           {value: "<Ctrl>", bad: true},
		"when a modifier is unknown":   {value: "<Hyper>d", bad: true},
		"when a modifier is unclosed":  {value: "<Ctrl d", bad: true},
		"when the key is unknown":      {value: "<Ctrl>F25", bad: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, ok := parseAccelerator(tc.value)
			assert.Equal(t, !tc.bad, ok)
			if !tc.bad {
				assert.Equal(t, tc.want, got)
			}
		})
	}
}

func TestRegisterReportsWhatHappened(t *testing.T) {
	tests := map[string]struct {
		showHide, quickNote string
		failure             error
		message             string
	}{
		"when both are free":   {message: "System-wide shortcuts registered."},
		"when one is taken":    {failure: registrationError{index: 1, cause: windows.ERROR_HOTKEY_ALREADY_REGISTERED}, message: "<Ctrl><Alt>n is already used by another application. Choose a different shortcut."},
		"when Windows refuses": {failure: registrationError{cause: windows.ERROR_ACCESS_DENIED}, message: "System-wide shortcuts could not be registered."},
		"when one is invalid":  {quickNote: "n", message: "n is not a valid shortcut. Use modifiers such as <Ctrl><Alt> followed by a key."},
		"when both are equal":  {showHide: "<Ctrl>a", quickNote: "<Control>A", message: "Choose a different shortcut for each action."},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			service := New("")
			service.listen = func([]hotkey, func(int)) (func(), error) { return func() {}, tc.failure }
			status, err := service.Register(context.Background(), tc.showHide, tc.quickNote)
			require.NoError(t, err)
			assert.Equal(t, tc.message, status.Message)
			assert.True(t, status.Available)
		})
	}
}

func TestShortcutsRunTheirHandlersAndAreReleased(t *testing.T) {
	var press func(int)
	released, shown, quick := 0, 0, 0
	service := New("")
	service.listen = func(_ []hotkey, pressed func(int)) (func(), error) {
		press = pressed
		return func() { released++ }, nil
	}
	service.SetHandlers(func() { shown++ }, func() { quick++ })
	for range 2 {
		_, err := service.Register(context.Background(), "", "")
		require.NoError(t, err)
	}
	press(0)
	press(1)
	press(5)
	service.Close()
	assert.Equal(t, []int{1, 1, 2}, []int{shown, quick, released})
}

func TestAShortcutTakenOnThisSystemIsReported(t *testing.T) {
	first, second := New(""), New("")
	defer first.Close()
	defer second.Close()
	status, err := first.Register(context.Background(), "<Ctrl><Alt><Shift>F21", "<Ctrl><Alt><Shift>F22")
	require.NoError(t, err)
	require.Equal(t, "System-wide shortcuts registered.", status.Message)

	status, err = second.Register(context.Background(), "<Ctrl><Alt><Shift>F23", "<Ctrl><Alt><Shift>F22")

	require.NoError(t, err)
	assert.Equal(t, "<Ctrl><Alt><Shift>F22 is already used by another application. Choose a different shortcut.", status.Message)
	first.Close()
	status, err = second.Register(context.Background(), "<Ctrl><Alt><Shift>F23", "<Ctrl><Alt><Shift>F22")
	require.NoError(t, err)
	assert.Equal(t, "System-wide shortcuts registered.", status.Message)
}

func TestCommandsUseWindowsQuoting(t *testing.T) {
	assert.Equal(t, `dotnote --quick-note --user-data-dir "C:\Users\a b\p"`, New(`C:\Users\a b\p`).Status().QuickNoteCommand)
}

func TestDefaultsAreOfferedAndChosenShortcutsAreKept(t *testing.T) {
	service := New("")
	service.listen = func([]hotkey, func(int)) (func(), error) { return func() {}, nil }
	offered := service.Status()
	assert.Equal(t, []string{"<Ctrl><Alt>d", "<Ctrl><Alt>n"}, []string{offered.ShowHideAccel, offered.QuickNoteAccel})

	chosen, err := service.Register(context.Background(), "<Super><Shift>d", "<Super><Shift>n")

	require.NoError(t, err)
	assert.Equal(t, []string{"<Super><Shift>d", "<Super><Shift>n"}, []string{chosen.ShowHideAccel, chosen.QuickNoteAccel})
}
