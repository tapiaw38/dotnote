package cli

import (
	"os"
	"os/exec"
	"os/signal"
	"syscall"
)

func runChild(cmd *exec.Cmd) error {
	signals := make(chan os.Signal, 2)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGQUIT)
	defer signal.Stop(signals)
	return cmd.Run()
}
