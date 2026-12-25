package globalshortcuts

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	defaultShowHide  = "<Ctrl><Alt>d"
	defaultQuickNote = "<Ctrl><Alt>n"

	modifierNoRepeat = 0x4000
	messageHotkey    = 0x0312
	messageQuit      = 0x0012
)

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	registerHotKey   = user32.NewProc("RegisterHotKey")
	unregisterHotKey = user32.NewProc("UnregisterHotKey")
	getMessage       = user32.NewProc("GetMessageW")
	peekMessage      = user32.NewProc("PeekMessageW")
	postToThread     = user32.NewProc("PostThreadMessageW")
)

type threadMessage struct {
	window  uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	x, y    int32
	private uint32
}

type registrationError struct {
	index int
	cause error
}

func (e registrationError) Error() string { return fmt.Sprintf("register hotkey: %v", e.cause) }

func (e registrationError) Unwrap() error { return e.cause }

type Service struct {
	mu           sync.Mutex
	registration sync.Mutex
	profile      string
	status       Status
	onShow       func()
	onQuick      func()
	stop         func()
	closed       bool
	listen       func(keys []hotkey, pressed func(int)) (func(), error)
}

func quoteArgument(value string) string { return `"` + value + `"` }

func New(profile string) *Service {
	status := fallbackStatus(profile, "Choose your system-wide shortcuts and register them.")
	status.Available = true
	status.ShowHideAccel = defaultShowHide
	status.QuickNoteAccel = defaultQuickNote
	return &Service{profile: profile, status: status, listen: listenHotkeys}
}

func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

func (s *Service) SetHandlers(showHide, quickNote func()) {
	s.mu.Lock()
	s.onShow = showHide
	s.onQuick = quickNote
	s.mu.Unlock()
}

func (s *Service) Register(_ context.Context, showHide, quickNote string) (Status, error) {
	s.registration.Lock()
	defer s.registration.Unlock()
	if s.closed {
		return s.Status(), nil
	}
	if strings.TrimSpace(showHide) == "" {
		showHide = defaultShowHide
	}
	if strings.TrimSpace(quickNote) == "" {
		quickNote = defaultQuickNote
	}
	accelerators := []string{showHide, quickNote}
	keys := make([]hotkey, len(accelerators))
	for i, accelerator := range accelerators {
		key, ok := parseAccelerator(accelerator)
		if !ok {
			return s.report(showHide, quickNote, accelerator+" is not a valid shortcut. Use modifiers such as <Ctrl><Alt> followed by a key."), nil
		}
		keys[i] = key
	}
	if keys[0] == keys[1] {
		return s.report(showHide, quickNote, "Choose a different shortcut for each action."), nil
	}
	s.release()
	stop, err := s.listen(keys, s.pressed)
	if err != nil {
		var failure registrationError
		if errors.As(err, &failure) && errors.Is(err, windows.ERROR_HOTKEY_ALREADY_REGISTERED) {
			return s.report(showHide, quickNote, accelerators[failure.index]+" is already used by another application. Choose a different shortcut."), nil
		}
		return s.report(showHide, quickNote, "System-wide shortcuts could not be registered."), nil
	}
	s.stop = stop
	return s.report(showHide, quickNote, "System-wide shortcuts registered."), nil
}

func (s *Service) report(showHide, quickNote, message string) Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status.Message = message
	s.status.ShowHideAccel = showHide
	s.status.QuickNoteAccel = quickNote
	return s.status
}

func (s *Service) pressed(index int) {
	s.mu.Lock()
	handlers := []func(){s.onShow, s.onQuick}
	s.mu.Unlock()
	if index >= 0 && index < len(handlers) && handlers[index] != nil {
		handlers[index]()
	}
}

func (s *Service) release() {
	if s.stop != nil {
		s.stop()
		s.stop = nil
	}
}

func (s *Service) Close() {
	s.registration.Lock()
	defer s.registration.Unlock()
	s.closed = true
	s.release()
}

func listenHotkeys(keys []hotkey, pressed func(int)) (func(), error) {
	type result struct {
		thread uint32
		err    error
	}
	ready := make(chan result, 1)
	done := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)
		var message threadMessage
		_, _, _ = peekMessage.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0, 0)
		registered := 0
		defer func() {
			for i := range registered {
				_, _, _ = unregisterHotKey.Call(0, uintptr(i+1))
			}
		}()
		for i, key := range keys {
			ok, _, err := registerHotKey.Call(0, uintptr(i+1), uintptr(key.modifiers|modifierNoRepeat), uintptr(key.key))
			if ok == 0 {
				ready <- result{err: registrationError{index: i, cause: err}}
				return
			}
			registered++
		}
		ready <- result{thread: windows.GetCurrentThreadId()}
		for {
			received, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
			if int32(received) <= 0 {
				return
			}
			if message.message == messageHotkey {
				pressed(int(message.wParam) - 1)
			}
		}
	}()
	started := <-ready
	if started.err != nil {
		<-done
		return nil, started.err
	}
	return func() {
		_, _, _ = postToThread.Call(uintptr(started.thread), messageQuit, 0, 0)
		<-done
	}, nil
}
