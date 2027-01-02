package cleanup

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

const ScanInterval = time.Hour

type Scheduler struct {
	service *Service
	every   time.Duration
	wake    chan struct{}
	changed chan struct{}
	stop    chan struct{}
	done    chan struct{}
	once    sync.Once
	mu      sync.Mutex
	started bool
	closed  bool
}

func NewScheduler(service *Service, every time.Duration) *Scheduler {
	return &Scheduler{service: service, every: every, wake: make(chan struct{}, 1), changed: make(chan struct{}, 1), stop: make(chan struct{}), done: make(chan struct{})}
}

func (s *Scheduler) Start() {
	s.mu.Lock()
	if s.started || s.closed {
		s.mu.Unlock()
		return
	}
	s.started = true
	go s.run()
	s.mu.Unlock()
	s.Resume()
}

func (s *Scheduler) Resume()  { signal(s.wake) }
func (s *Scheduler) Changed() { signal(s.changed) }

func signal(ch chan struct{}) {
	select {
	case ch <- struct{}{}:
	default:
	}
}

func (s *Scheduler) Close() {
	s.once.Do(func() {
		s.mu.Lock()
		s.closed = true
		started := s.started
		close(s.stop)
		s.mu.Unlock()
		if started {
			<-s.done
		}
	})
}

func (s *Scheduler) run() {
	defer close(s.done)
	ticker := time.NewTicker(s.every)
	defer ticker.Stop()
	var scanned, purged time.Time
	dirty := false
	for {
		select {
		case <-s.stop:
			return
		case <-ticker.C:
		case <-s.wake:
		case <-s.changed:
			dirty = true
			continue
		}
		now := s.service.now()
		if dirty || due(scanned, now) {
			if err := s.service.CleanAttachments(context.Background()); err != nil {
				slog.Error("attachment cleanup failed")
			} else {
				scanned, dirty = now, false
			}
		}
		if due(purged, now) {
			acquired, err := s.service.backup.WithCleanupLock(func() error { return s.service.library.PurgeTrash(context.Background(), now) })
			if err != nil {
				slog.Error("trash cleanup failed")
			} else if acquired {
				purged = now
			}
		}
	}
}

func due(last, now time.Time) bool {
	return last.IsZero() || now.Before(last) || now.Sub(last) >= 24*time.Hour
}
