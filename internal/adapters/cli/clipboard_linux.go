package cli

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"time"
)

func copyNoteLink(ctx context.Context, link string) error {
	var commands [][]string
	if os.Getenv("WAYLAND_DISPLAY") != "" || os.Getenv("WAYLAND_SOCKET") != "" {
		commands = append(commands, []string{"wl-copy"})
	}
	if os.Getenv("DISPLAY") != "" {
		commands = append(commands, []string{"xclip", "-selection", "clipboard"}, []string{"xsel", "--clipboard", "--input"})
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for _, args := range commands {
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		cmd.Stdin = strings.NewReader(link)
		if err := cmd.Run(); err == nil {
			return nil
		}
	}
	return errors.New("Could not copy to the clipboard. Install wl-copy, xclip, or xsel for your desktop, or run dotnote link without --copy.")
}
