package engine

import (
	"context"
	"errors"
	"sync"
	"time"
)

type Runner struct {
	engine  *Engine
	clock   Clock
	mu      sync.Mutex
	cancel  context.CancelFunc
	done    chan struct{}
	wake    chan struct{}
	edit    chan struct{}
	stop    chan struct{}
	wait    time.Duration
	now     context.CancelFunc
	nowDone chan struct{}
}

func NewRunner(engine *Engine, clock Clock) *Runner {
	if clock == nil {
		clock = RealClock{}
	}
	return &Runner{engine: engine, clock: clock, wake: make(chan struct{}, 1), edit: make(chan struct{}, 1), stop: make(chan struct{}, 1)}
}

func (r *Runner) Start() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	r.done = make(chan struct{})
	go r.loop(ctx)
	r.kick()
}

func (r *Runner) Close() {
	r.mu.Lock()
	cancel := r.cancel
	done := r.done
	now := r.now
	nowDone := r.nowDone
	r.cancel = nil
	r.mu.Unlock()
	if now != nil {
		now()
	}
	if cancel != nil {
		cancel()
	}
	if nowDone != nil {
		<-nowDone
	}
	if done != nil {
		<-done
	}
}

func (r *Runner) NotifyEdit() { r.signal(r.edit) }

func (r *Runner) NotifySession() {
	r.engine.setPhase("idle", "")
	r.clearWait()
	r.signal(r.stop)
	r.kick()
}

func (r *Runner) SyncNow(ctx context.Context) error {
	r.clearWait()
	r.engine.setPhase("idle", "")
	r.signal(r.stop)
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	r.mu.Lock()
	r.now = cancel
	r.nowDone = done
	r.mu.Unlock()
	defer func() {
		cancel()
		close(done)
		r.mu.Lock()
		if r.nowDone == done {
			r.now = nil
			r.nowDone = nil
		}
		r.mu.Unlock()
	}()
	return r.engine.Sync(runCtx)
}

func (r *Runner) kick() { r.signal(r.wake) }

func (r *Runner) signal(ch chan struct{}) {
	select {
	case ch <- struct{}{}:
	default:
	}
}

func (r *Runner) clearWait() {
	r.mu.Lock()
	r.wait = 0
	r.mu.Unlock()
}

func (r *Runner) loop(ctx context.Context) {
	defer close(r.done)
	var editTimer, waitTimer <-chan time.Time
	tick := r.clock.After(time.Minute)
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.wake:
			if waitTimer == nil {
				waitTimer = r.run(ctx, false)
			}
		case <-r.stop:
			waitTimer = nil
		case <-r.edit:
			editTimer = r.clock.After(5 * time.Second)
		case <-editTimer:
			editTimer = nil
			if waitTimer == nil {
				waitTimer = r.run(ctx, false)
			}
		case <-tick:
			tick = r.clock.After(time.Minute)
			if waitTimer == nil {
				waitTimer = r.run(ctx, false)
			}
		case <-waitTimer:
			waitTimer = r.run(ctx, true)
		}
	}
}

func (r *Runner) run(ctx context.Context, due bool) <-chan time.Time {
	state, err := r.engine.store.SyncState(ctx)
	if err != nil || !state.Enabled {
		return nil
	}
	status, _ := r.engine.Status(ctx)
	if !due && status.Phase == "paused" && !retryPause(status.Reason) {
		return nil
	}
	if !due && status.Phase == "paused" && retryPause(status.Reason) {
		return r.clock.After(30 * time.Minute)
	}
	r.mu.Lock()
	wait := r.wait
	r.mu.Unlock()
	if !due && wait > 0 {
		return r.clock.After(wait)
	}
	err = r.engine.Sync(ctx)
	if err == nil {
		r.clearWait()
		return nil
	}
	var stopped halt
	if errors.As(err, &stopped) && stopped.temporary {
		r.mu.Lock()
		r.wait = nextWait(r.wait)
		wait = r.wait
		r.mu.Unlock()
		return r.clock.After(wait)
	}
	if status, _ := r.engine.Status(ctx); status.Phase == "paused" && retryPause(status.Reason) {
		return r.clock.After(30 * time.Minute)
	}
	return nil
}

func retryPause(reason string) bool {
	switch reason {
	case "session", "plan", "free_ended", "quota", "keyring":
		return true
	}
	return false
}
