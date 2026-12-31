package codeeditor

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"dotnote/internal/domain"
)

type Launcher interface {
	Editors() []string
	Terminals() []string
	Validate(domain.CodeEditorSettings) error
	ValidateFolder(string) error
	Resolve(string, bool, domain.CodeLink) (*ResolvedFile, error)
	Open(domain.CodeEditorSettings, *ResolvedFile, int) error
}

var ErrEditorConfiguration = errors.New("invalid editor configuration")

func customCommand(settings domain.CodeEditorSettings) ([]string, error) {
	args, err := parseCommand(settings.Command)
	if err != nil || strings.Contains(args[0], "{file}") || strings.Contains(args[0], "{line}") || !strings.Contains(strings.Join(args[1:], "\x00"), "{file}") || forbiddenCustomProgram(args[0]) {
		return nil, ErrEditorConfiguration
	}
	if _, err := findProgram(args[0]); err != nil {
		return nil, ErrEditorConfiguration
	}
	return args, nil
}

func resolveWindowsProgram(name string, lookup func(string) (string, error)) (string, error) {
	extension := filepath.Ext(name)
	if strings.EqualFold(extension, ".bat") || strings.EqualFold(extension, ".cmd") {
		return "", ErrEditorConfiguration
	}
	if extension == "" {
		name += ".exe"
	}
	program, err := lookup(name)
	if err == nil {
		return program, validateNativeExecutable(program)
	}
	if !strings.EqualFold(name, "code.exe") && !strings.EqualFold(name, "cursor.exe") {
		return "", err
	}
	launcher, launcherErr := lookup(strings.TrimSuffix(name, filepath.Ext(name)) + ".cmd")
	if launcherErr != nil {
		return "", err
	}
	program, fallbackErr := verifiedWindowsFallback(name, launcher)
	if fallbackErr != nil {
		return "", fallbackErr
	}
	if err := validateNativeExecutable(program); err != nil {
		return "", err
	}
	return program, nil
}

func terminalCommandArgs(terminal string, line int, file string) []string {
	command := []string{"nvim", fmt.Sprintf("+%d", line), "--", file}
	switch terminal {
	case "ghostty", "alacritty", "xterm":
		return append([]string{"-e"}, command...)
	case "kitty":
		return command
	case "wezterm":
		return append([]string{"start", "--always-new-process", "--"}, command...)
	case "gnome-terminal":
		return append([]string{"--window", "--"}, command...)
	case "konsole":
		return append([]string{"--separate", "-e"}, command...)
	default:
		return nil
	}
}

func validateNativeExecutable(path string) error {
	extension := filepath.Ext(path)
	if strings.EqualFold(extension, ".bat") || strings.EqualFold(extension, ".cmd") {
		return ErrEditorConfiguration
	}
	return nil
}

func escapeWindowsTerminalArgs(args []string) []string {
	result := make([]string, len(args))
	for i, arg := range args {
		result[i] = strings.ReplaceAll(arg, ";", `\;`)
	}
	return result
}

func replace(args []string, file string, line int) []string {
	result := make([]string, len(args))
	for i, arg := range args {
		result[i] = strings.ReplaceAll(strings.ReplaceAll(arg, "{file}", file), "{line}", fmt.Sprint(line))
	}
	return result
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func parseCommand(value string) ([]string, error) {
	characters := []rune(value)
	var args []string
	var current strings.Builder
	var quote rune
	started := false
	for index := 0; index < len(characters); index++ {
		char := characters[index]
		if char == '\\' && quote != '\'' && index+1 == len(characters) {
			return nil, ErrEditorConfiguration
		}
		if char == '\\' && quote != '\'' && index+1 < len(characters) {
			next := characters[index+1]
			if next == quote || next == '\\' || next == ' ' || next == '\t' {
				current.WriteRune(next)
				started = true
				index++
				continue
			}
			current.WriteRune(char)
			started = true
			continue
		}
		if quote != 0 {
			if char == quote {
				quote = 0
			} else {
				current.WriteRune(char)
			}
			continue
		}
		if char == '\'' || char == '"' {
			quote = char
			started = true
			continue
		}
		if char == ' ' || char == '\t' || char == '\n' {
			if started {
				args = append(args, current.String())
				current.Reset()
				started = false
			}
			continue
		}
		current.WriteRune(char)
		started = true
	}
	if quote != 0 {
		return nil, ErrEditorConfiguration
	}
	if started {
		args = append(args, current.String())
	}
	if len(args) == 0 || args[0] == "" {
		return nil, ErrEditorConfiguration
	}
	return args, nil
}
