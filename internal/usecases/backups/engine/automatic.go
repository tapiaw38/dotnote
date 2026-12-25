package engine

import (
	"context"
	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
)

type AutomaticConfig = domain.AutomaticBackupConfig
type AutomaticStatus struct {
	Folder    *string `json:"folder"`
	File      *string `json:"file"`
	Enabled   bool    `json:"enabled"`
	LastSaved *int64  `json:"lastSaved"`
	Problem   string  `json:"problem"`
	Working   bool    `json:"working"`
	Paused    bool    `json:"paused"`
}
type AutomaticFiles interface {
	Resolve(string) (string, error)
	Load(string) (AutomaticConfig, error)
	Save(string, AutomaticConfig) error
	Prepare(string, string) (string, error)
	Verify(string, string) (string, error)
}
type Automatic struct {
	mu       sync.Mutex
	runMu    sync.Mutex
	profile  string
	backup   *Service
	files    AutomaticFiles
	config   AutomaticConfig
	status   AutomaticStatus
	dirty    bool
	timer    *time.Timer
	interval time.Duration
	onState  func(AutomaticStatus)
}

func NewAutomatic(profile string, b *Service, f AutomaticFiles, interval time.Duration) *Automatic {
	if interval <= 0 {
		interval = 650 * time.Millisecond
	}
	config, _ := f.Load(profile)
	a := &Automatic{profile: profile, backup: b, files: f, config: config, interval: interval, onState: func(AutomaticStatus) {}}
	folder := config.Folder
	if folder != "" {
		a.status.Folder = &folder
		a.status.Enabled = true
		file := filepath.Join(folder, "Dotnote Backup", "data", "library.sqlite")
		a.status.File = &file
		if err := b.HasLibrary(); err != nil {
			a.status.Paused = true
			a.status.Problem = "The active library was missing at startup. Restore it from a backup before continuing."
		}
	}
	return a
}
func (a *Automatic) SetListener(fn func(AutomaticStatus)) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if fn == nil {
		fn = func(AutomaticStatus) {}
	}
	a.onState = fn
}
func (a *Automatic) emit()                { a.mu.Lock(); state, fn := a.status, a.onState; a.mu.Unlock(); fn(state) }
func (a *Automatic) Get() AutomaticStatus { a.mu.Lock(); defer a.mu.Unlock(); return a.status }
func (a *Automatic) Changed() {
	a.mu.Lock()
	a.dirty = true
	if a.config.Folder != "" && !a.status.Paused {
		if a.timer != nil {
			a.timer.Stop()
		}
		a.timer = time.AfterFunc(a.interval, func() { _ = a.run() })
	}
	a.mu.Unlock()
}
func (a *Automatic) Apply(selected string) (AutomaticStatus, error) {
	target, err := a.files.Resolve(selected)
	if err != nil {
		return a.Get(), err
	}
	a.runMu.Lock()
	defer a.runMu.Unlock()
	a.mu.Lock()
	if a.status.Paused && target == a.config.Folder {
		a.mu.Unlock()
		return a.Get(), apperrors.NewApplicationError(mappings.BackupPausedError, nil)
	}
	owner := a.config.Owner
	if owner == "" {
		owner = uuid.NewString()
	}
	a.mu.Unlock()
	if err := a.files.Save(a.profile, AutomaticConfig{Owner: owner}); err != nil {
		return a.Get(), err
	}
	file, err := a.files.Prepare(target, owner)
	if err != nil {
		return a.Get(), err
	}
	if err = a.backup.Create(context.Background(), file, true); err != nil {
		return a.Get(), err
	}
	cfg := AutomaticConfig{Owner: owner, Folder: target}
	if err = a.files.Save(a.profile, cfg); err != nil {
		return a.Get(), err
	}
	a.mu.Lock()
	a.config = cfg
	a.status = AutomaticStatus{Folder: &target, File: &file, Enabled: true, LastSaved: timePtr(time.Now().UnixMilli())}
	a.dirty = true
	a.status.Problem = ""
	a.timer = time.AfterFunc(a.interval, func() { _ = a.run() })
	a.mu.Unlock()
	a.emit()
	return a.Get(), nil
}
func (a *Automatic) Disable() (AutomaticStatus, error) {
	a.runMu.Lock()
	defer a.runMu.Unlock()
	a.mu.Lock()
	cfg := a.config
	cfg.Folder = ""
	if a.timer != nil {
		a.timer.Stop()
		a.timer = nil
	}
	a.mu.Unlock()
	if err := a.files.Save(a.profile, cfg); err != nil {
		return a.Get(), err
	}
	a.mu.Lock()
	a.config = cfg
	a.dirty = false
	a.status = AutomaticStatus{}
	a.mu.Unlock()
	a.emit()
	return a.Get(), nil
}
func (a *Automatic) Now() AutomaticStatus { _ = a.run(); return a.Get() }
func (a *Automatic) Restored() {
	a.mu.Lock()
	a.status.Paused = false
	a.status.Problem = ""
	a.mu.Unlock()
	a.Changed()
	a.emit()
}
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
