package chime

import (
	"context"
	"os/exec"
)

var players = []string{"pw-play", "paplay", "aplay"}

func playFile(ctx context.Context, player, file string) error {
	return exec.CommandContext(ctx, player, file).Run()
}
