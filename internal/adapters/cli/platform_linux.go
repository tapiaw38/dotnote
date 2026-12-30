package cli

import (
	"errors"
	"syscall"
)

func Available() bool           { return true }
func brokenPipe(err error) bool { return errors.Is(err, syscall.EPIPE) }
