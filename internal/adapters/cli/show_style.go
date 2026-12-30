package cli

import (
	"os"
	"strings"

	"github.com/rivo/uniseg"
)

type showStyle struct{ enabled bool }

func terminalStyle(terminal bool) showStyle {
	_, noColor := os.LookupEnv("NO_COLOR")
	return showStyle{enabled: terminal && !noColor && os.Getenv("TERM") != "dumb"}
}

func (s showStyle) apply(code, value string) string {
	if !s.enabled || value == "" {
		return value
	}
	return "\x1b[" + code + "m" + value + "\x1b[0m"
}

func stripStyles(value string) string {
	var result strings.Builder
	for i := 0; i < len(value); {
		if value[i] == '\x1b' && i+1 < len(value) && value[i+1] == '[' {
			if end := strings.IndexByte(value[i+2:], 'm'); end >= 0 {
				i += end + 3
				continue
			}
		}
		result.WriteByte(value[i])
		i++
	}
	return result.String()
}

func displayWidth(value string) int { return uniseg.StringWidth(stripStyles(value)) }
