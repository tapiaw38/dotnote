package fsutiltest

import (
	"errors"

	"golang.org/x/sys/windows"
)

func lacksSymlinkPrivilege(err error) bool {
	return errors.Is(err, windows.ERROR_PRIVILEGE_NOT_HELD)
}
