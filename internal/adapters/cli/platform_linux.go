package cli

import (
	"errors"
	"syscall"

	"golang.org/x/sys/unix"
)

func Available() bool           { return true }
func brokenPipe(err error) bool { return errors.Is(err, syscall.EPIPE) }

func terminalSize(fd uintptr) (int, int) {
	if size, err := unix.IoctlGetWinsize(int(fd), unix.TIOCGWINSZ); err == nil && size.Col > 0 && size.Row > 0 {
		return int(size.Col), int(size.Row)
	}
	return 80, 24
}
