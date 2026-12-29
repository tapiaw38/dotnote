package globalshortcuts

import (
	"context"
	"errors"
	"strings"
	"sync"

	"golang.org/x/sys/windows"
)

const (
	defaultShowHide  = "<Ctrl><Alt>d"
	defaultQuickNote = "<Ctrl><Alt>n"
)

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
