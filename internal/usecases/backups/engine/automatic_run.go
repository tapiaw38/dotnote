package engine

import (
	"context"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"path/filepath"
	"time"
)

func (a *Automatic) run() error {
	a.runMu.Lock()
	defer a.runMu.Unlock()
	a.mu.Lock()
	if a.timer != nil {
		a.timer.Stop()
		a.timer = nil
	}
	if a.config.Folder == "" || a.status.Paused {
		a.mu.Unlock()
		return nil
	}
	folder, owner := a.config.Folder, a.config.Owner
	a.dirty = false
	a.status.Working = true
	file := filepath.Join(folder, "Dotnote Backup", "data", "library.sqlite")
	a.status.File = &file
	a.mu.Unlock()
	a.emit()
	err := error(nil)
	if _, e := a.files.Verify(folder, owner); e != nil {
		err = e
	} else {
		err = a.backup.Create(context.Background(), file, true)
	}
	a.mu.Lock()
	a.status.Working = false
	if err != nil {
		a.status.Problem = apperrors.Wrap(mappings.BackupCreateError, err).Message()
	} else {
		a.status.Problem = ""
		a.status.LastSaved = timePtr(time.Now().UnixMilli())
	}
	again := a.dirty && a.config.Folder != "" && !a.status.Paused
	if again {
		a.timer = time.AfterFunc(a.interval, func() { _ = a.run() })
	}
	a.mu.Unlock()
	a.emit()
	return err
}

func (a *Automatic) Flush() {
	a.mu.Lock()
	if a.timer != nil {
		a.timer.Stop()
		a.timer = nil
	}
	a.mu.Unlock()
	_ = a.run()
}

func timePtr(n int64) *int64 { return &n }
