package engine

import (
	"math/rand"
	"time"
)

func nextWait(current time.Duration) time.Duration {
	if current <= 0 {
		current = time.Second
	} else {
		current *= 2
	}
	if current > 10*time.Minute {
		current = 10 * time.Minute
	}
	jitter := time.Duration(rand.Int63n(int64(current/2) + 1))
	return current + jitter
}
