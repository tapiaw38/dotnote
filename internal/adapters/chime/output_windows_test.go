package chime

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestPlayingAMissingFileFails(t *testing.T) {
	assert.Error(t, playFile(context.Background(), players[0], filepath.Join(t.TempDir(), "missing.wav")))
}

func TestNoticesDoNotBlockTheCaller(t *testing.T) {
	player := New()
	start := time.Now()

	player.Proposed()
	player.Preview(false)

	assert.Less(t, time.Since(start), 100*time.Millisecond)
	assert.Eventually(t, func() bool {
		player.mu.Lock()
		defer player.mu.Unlock()
		return !player.playing
	}, 15*time.Second, 50*time.Millisecond)
}
