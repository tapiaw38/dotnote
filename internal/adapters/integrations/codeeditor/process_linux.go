package codeeditor

import (
	"context"
	"os/exec"
)

func startProcess(ctx context.Context, program string, args []string) error {
	command := exec.CommandContext(ctx, program, args...)
	if err := command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}
