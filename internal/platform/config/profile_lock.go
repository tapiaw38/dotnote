package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var lockDirectorySelected = func(string) {}
var ErrProfileInUse = errors.New("profile is already in use by another Dotnote process")

func (p Profile) lockDirectory() (string, error) {
	if p.LegacyDir == "" {
		return p.Dir, nil
	}
	_, err := os.Stat(p.Dir)
	if err == nil {
		return p.Dir, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	_, err = os.Stat(p.LegacyDir)
	if err == nil {
		return p.LegacyDir, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	return p.Dir, nil
}

func (p Profile) TryAcquireLock() (*os.File, error) {
	return p.tryAcquireLock(false)
}

func (p Profile) TryAcquireExistingLock() (*os.File, error) {
	p.LegacyDir = ""
	return p.tryAcquireLock(true)
}

func (p Profile) tryAcquireLock(existingOnly bool) (*os.File, error) {
	for range 8 {
		dir, err := p.lockDirectory()
		if err != nil {
			return nil, fmt.Errorf("select profile directory: %w", err)
		}
		lockDirectorySelected(dir)
		if !existingOnly && (dir != p.LegacyDir || p.LegacyDir == "") {
			if err := os.MkdirAll(dir, 0o700); err != nil {
				return nil, fmt.Errorf("create profile directory: %w", err)
			}
		}
		if err := os.Chmod(dir, 0o700); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, fmt.Errorf("secure profile directory: %w", err)
		}
		path := filepath.Join(dir, "dotnote.lock")
		lock, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("open profile lock: %w", err)
		}
		if err := lockExclusive(lock); err != nil {
			lock.Close()
			return nil, ErrProfileInUse
		}
		actual, statErr := lock.Stat()
		current, pathErr := os.Stat(path)
		selected, selectErr := p.lockDirectory()
		if statErr == nil && pathErr == nil && selectErr == nil && selected == dir && os.SameFile(actual, current) {
			return lock, nil
		}
		lock.Close()
		if selectErr != nil {
			return nil, fmt.Errorf("select profile directory: %w", selectErr)
		}
	}
	return nil, errors.New("profile directory changed while acquiring its lock")
}
