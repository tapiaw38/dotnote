package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func (p Profile) TryAcquireLock() (*os.File, error) {
	lockDir := p.Dir
	if p.LegacyDir != "" {
		if _, err := os.Stat(p.Dir); errors.Is(err, os.ErrNotExist) {
			if _, legacyErr := os.Stat(p.LegacyDir); legacyErr == nil {
				lockDir = p.LegacyDir
			}
		}
	}
	if err := os.MkdirAll(lockDir, 0o700); err != nil {
		return nil, fmt.Errorf("create profile directory: %w", err)
	}
	if err := os.Chmod(lockDir, 0o700); err != nil {
		return nil, fmt.Errorf("secure profile directory: %w", err)
	}
	lock, err := os.OpenFile(filepath.Join(lockDir, "dotnote.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open profile lock: %w", err)
	}
	if err := lockExclusive(lock); err != nil {
		lock.Close()
		return nil, errors.New("profile is already in use by another Dotnote process")
	}
	return lock, nil
}

func CheckElectronLock(dir string) error { return checkElectronLock(dir) }

func checkElectronLock(dir string) error {
	link := filepath.Join(dir, "SingletonLock")
	target, err := os.Readlink(link)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect Electron profile lock: %w", err)
	}
	hostPart, pidPart, ok := strings.Cut(filepath.Base(target), "-")
	if !ok {
		return fmt.Errorf("Electron profile lock is present; close the other app")
	}
	if index := strings.LastIndex(filepath.Base(target), "-"); index >= 0 {
		hostPart, pidPart = filepath.Base(target)[:index], filepath.Base(target)[index+1:]
	}
	pid, err := strconv.Atoi(pidPart)
	if err != nil || pid <= 0 {
		return fmt.Errorf("Electron profile lock is present; close the other app")
	}
	host, hostErr := hostname()
	if hostErr == nil && hostPart == host && processAlive(pid) {
		return fmt.Errorf("profile is in use by Electron (PID %d); close it first", pid)
	}
	return nil
}

var hostname = os.Hostname
var timeNow = time.Now
var processAlive = isProcessAlive

func (p Profile) SnapshotFirstUse() (string, error) {
	backups := filepath.Join(p.Dir, "backups")
	entries, err := os.ReadDir(backups)
	if err == nil {
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), "wails-first-run-") {
				return filepath.Join(backups, entry.Name()), nil
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if err := os.MkdirAll(backups, 0o700); err != nil {
		return "", err
	}
	name := filepath.Join(backups, "wails-first-run-"+timeNow().UTC().Format("20060102T150405Z"))
	if err := os.Mkdir(name, 0o700); err != nil {
		return "", err
	}
	children, err := os.ReadDir(p.Dir)
	if err != nil {
		return "", err
	}
	for _, entry := range children {
		if entry.Name() == "dotnote.lock" || unreadableWhileOpen(entry.Name()) {
			continue
		}
		if entry.Name() == "backups" {
			backupEntries, err := os.ReadDir(backups)
			if err != nil {
				return "", err
			}
			backupCopy := filepath.Join(name, "backups")
			if err := os.Mkdir(backupCopy, 0o700); err != nil {
				return "", err
			}
			for _, backup := range backupEntries {
				if backup.Name() == filepath.Base(name) {
					continue
				}
				if err := copyPath(filepath.Join(backups, backup.Name()), filepath.Join(backupCopy, backup.Name())); err != nil {
					return "", fmt.Errorf("snapshot profile: %w", err)
				}
			}
			continue
		}
		if err := copyPath(filepath.Join(p.Dir, entry.Name()), filepath.Join(name, entry.Name())); err != nil {
			return "", fmt.Errorf("snapshot profile: %w", err)
		}
	}
	return name, nil
}

func copyPath(src, dst string) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(src)
		if err != nil {
			return err
		}
		return os.Symlink(target, dst)
	}
	if info.IsDir() {
		if err := os.Mkdir(dst, info.Mode().Perm()); err != nil {
			return err
		}
		children, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, child := range children {
			if err := copyPath(filepath.Join(src, child.Name()), filepath.Join(dst, child.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	if !info.Mode().IsRegular() {
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, info.Mode().Perm())
	if err != nil {
		return err
	}
	_, copyErr := out.ReadFrom(in)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
