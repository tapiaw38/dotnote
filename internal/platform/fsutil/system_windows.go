package fsutil

import (
	"errors"
	"io/fs"
	"os"
)

var errLinkRefused = errors.New("refusing to follow a link")

func isLink(info fs.FileInfo) bool {
	return info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0
}

func OpenNoFollow(path string, flag int, perm os.FileMode) (*os.File, error) {
	before, err := os.Lstat(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if before != nil && isLink(before) {
		return nil, &os.PathError{Op: "open", Path: path, Err: errLinkRefused}
	}
	file, err := os.OpenFile(path, flag&^os.O_TRUNC, perm)
	if err != nil {
		return nil, err
	}
	if err := verifyOpened(file, path, before, flag); err != nil {
		file.Close()
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return file, nil
}

func verifyOpened(file *os.File, path string, before fs.FileInfo, flag int) error {
	if before == nil {
		created, err := os.Lstat(path)
		if err != nil {
			return err
		}
		before = created
	}
	opened, err := file.Stat()
	if err != nil {
		return err
	}
	if isLink(before) || !os.SameFile(before, opened) {
		return errLinkRefused
	}
	if flag&os.O_TRUNC != 0 {
		return file.Truncate(0)
	}
	return nil
}

func syncDirectory(string) error { return nil }
