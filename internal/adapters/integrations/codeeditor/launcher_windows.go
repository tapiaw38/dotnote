package codeeditor

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"dotnote/internal/domain"
)

type launcher struct{}

func New() Launcher { return launcher{} }

func (launcher) Resolve(folder string, linked bool, link domain.CodeLink) (string, error) {
	home, _ := os.UserHomeDir()
	root, err := CodeFolderRoot(folder, linked, home)
	if err != nil {
		return "", err
	}
	return ResolveCodeFile(root, link)
}

func findProgram(name string) (string, error) {
	return resolveWindowsProgram(name, exec.LookPath)
}

func (launcher) Editors() []string { return installed([]string{"code", "cursor", "zed", "nvim"}) }

func (launcher) Terminals() []string { return installed([]string{"wt", "WindowsTerminal"}) }

func installed(names []string) []string {
	result := make([]string, 0, len(names))
	for _, name := range names {
		if _, err := findProgram(name); err == nil {
			result = append(result, name)
		}
	}
	return result
}

func (l launcher) Validate(settings domain.CodeEditorSettings) error {
	if settings.Editor == "custom" {
		_, err := customCommand(settings)
		return err
	}
	if !contains(l.Editors(), settings.Editor) {
		return ErrEditorConfiguration
	}
	if settings.Editor == "nvim" && !contains(l.Terminals(), settings.Terminal) {
		return ErrEditorConfiguration
	}
	return nil
}

func (l launcher) Open(ctx context.Context, settings domain.CodeEditorSettings, file string, line int) error {
	var custom []string
	if settings.Editor == "custom" {
		var err error
		custom, err = customCommand(settings)
		if err != nil {
			return err
		}
	} else if err := l.Validate(settings); err != nil {
		return err
	}
	var program string
	var args []string
	switch settings.Editor {
	case "nvim":
		program, _ = findProgram(settings.Terminal)
		args = escapeWindowsTerminalArgs([]string{"-w", "new", "new-tab", "--", "nvim", fmt.Sprintf("+%d", line), "--", file})
	case "custom":
		program, _ = findProgram(custom[0])
		args = replace(custom[1:], file, line)
	case "zed":
		program, _ = findProgram(settings.Editor)
		args = []string{fmt.Sprintf("%s:%d", file, line)}
	default:
		program, _ = findProgram(settings.Editor)
		args = []string{"--goto", fmt.Sprintf("%s:%d", file, line)}
	}
	command := exec.CommandContext(ctx, program, args...)
	if err := command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}
