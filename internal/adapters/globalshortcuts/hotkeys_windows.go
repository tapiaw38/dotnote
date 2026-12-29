package globalshortcuts

import (
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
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
