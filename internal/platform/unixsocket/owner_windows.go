package unixsocket

import (
	"errors"
	"io/fs"

	"golang.org/x/sys/windows"
)

func OwnedByUser(fs.FileInfo) bool { return true }

func refused(err error) bool { return errors.Is(err, windows.WSAECONNREFUSED) }
