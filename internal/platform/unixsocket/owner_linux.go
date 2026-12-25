package unixsocket

import (
	"errors"
	"io/fs"
	"os"
	"syscall"
)

func OwnedByUser(info fs.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Uid == uint32(os.Getuid())
}

func refused(err error) bool { return errors.Is(err, syscall.ECONNREFUSED) }
