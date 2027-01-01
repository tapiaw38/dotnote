package engine

import (
	"context"
	"time"
)

type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now() }

func (RealClock) After(delay time.Duration) <-chan time.Time { return time.After(delay) }

func (RealClock) Sleep(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
