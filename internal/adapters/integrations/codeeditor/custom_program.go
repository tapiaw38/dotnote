package codeeditor

import "strings"

func forbiddenCustomProgram(program string) bool {
	name := strings.ToLower(program)
	if index := strings.LastIndexAny(name, `/\`); index >= 0 {
		name = name[index+1:]
	}
	if strings.HasPrefix(name, "python") {
		return true
	}
	if index := strings.LastIndexByte(name, '.'); index >= 0 {
		name = name[:index]
	}
	switch name {
	case "sh", "bash", "zsh", "fish", "dash", "ksh", "csh", "tcsh", "nu", "env", "xargs", "cmd", "powershell", "pwsh", "wsl", "node", "deno", "bun", "ruby", "perl", "php", "lua", "osascript", "open", "xdg-open", "start":
		return true
	}
	return false
}
