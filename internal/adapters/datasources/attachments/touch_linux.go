package attachments

import (
	"os"
	"syscall"
	"time"

	"dotnote/internal/platform/fsutil"
)

func touchExisting(path string) error {
	file, err := fsutil.OpenNoFollow(path, os.O_RDONLY, 0)
	if err != nil {
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return ErrInvalidSource
	}
	now := syscall.NsecToTimeval(time.Now().UnixNano())
	return syscall.Futimes(int(file.Fd()), []syscall.Timeval{now, now})
}
