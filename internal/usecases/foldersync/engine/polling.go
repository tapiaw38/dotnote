package engine

import (
	"context"
	"time"
)

func (s *Service) StartPolling(interval time.Duration) {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	s.pollMu.Lock()
	if s.pollCancel != nil {
		s.pollMu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.pollCancel = cancel
	s.pollWG.Add(1)
	s.pollMu.Unlock()
	go func() {
		defer s.pollWG.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_ = s.SyncNow()
			}
		}
	}()
}

func (s *Service) StopPolling() {
	s.pollMu.Lock()
	cancel := s.pollCancel
	s.pollCancel = nil
	s.pollMu.Unlock()
	if cancel != nil {
		cancel()
		s.pollWG.Wait()
	}
}
