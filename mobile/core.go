package mobile

import (
	"encoding/json"
	"sync"
	"time"

	bootstrap "dotnote/internal/platform/bootstrap/mobile"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

type SecretStore interface {
	Get(id string) (string, error)
	Set(id string, value string) error
	Delete(id string) error
}

type EventSink interface {
	Emit(name string, payload string)
}

type Media struct {
	Data []byte
	Type string
}

type Core struct {
	mu      sync.RWMutex
	session *bootstrap.Session
	closed  bool
	targets map[string]any
}

func Open(profileDir string, timezone string, secrets SecretStore, events EventSink) (*Core, error) {
	return openWithClock(profileDir, timezone, secrets, events, time.Now)
}

func openWithClock(profileDir string, timezone string, secrets SecretStore, events EventSink, now func() time.Time) (*Core, error) {
	session, err := bootstrap.OpenWithClock(profileDir, timezone, secrets, events, now)
	if err != nil {
		return nil, openError(err)
	}
	return &Core{session: session, targets: targets(session)}, nil
}

func (c *Core) Capabilities() string {
	encoded, err := json.Marshal(capabilityNames)
	if err != nil {
		return "[]"
	}
	return string(encoded)
}

func (c *Core) Media(id string) (*Media, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.closed || c.session == nil {
		return nil, apperrors.NewApplicationError(mappings.MobileCoreClosedError, nil)
	}
	data, mime, err := c.session.Media(id)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.MobileMediaMissingError, err)
	}
	return &Media{Data: data, Type: mime}, nil
}

func (c *Core) Resume() {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if !c.closed && c.session != nil {
		c.session.Resume()
	}
}

func (c *Core) Pause() {
	done := make(chan struct{})
	go func() {
		defer close(done)
		c.mu.RLock()
		defer c.mu.RUnlock()
		if c.closed || c.session == nil {
			return
		}
		c.session.Pause()
	}()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	select {
	case <-done:
	case <-timer.C:
	}
}

func (c *Core) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	if c.session == nil {
		return nil
	}
	err := c.session.Close()
	c.session = nil
	return err
}

func openError(err error) error {
	if err == nil {
		return nil
	}
	return err
}
