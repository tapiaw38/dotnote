//go:build !android && !ios

package codeeditor

import "os/exec"

func startProcess(program string, args []string) error {
	command := exec.Command(program, args...)
	if err := command.Start(); err != nil {
		return err
	}
	go func() {
		_ = command.Wait()
	}()
	return nil
}
