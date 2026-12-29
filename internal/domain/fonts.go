package domain

import (
	"regexp"
	"strings"
)

const defaultFontFamily = "SFMono-Regular, Consolas, Liberation Mono, Menlo, Courier, monospace"

var familyControl = regexp.MustCompile(`[\x00-\x1f\x7f]`)

func validFontFamily(value string) bool {
	if len(value) > 256 || familyControl.MatchString(value) {
		return false
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return true
	}
	var parts []string
	start := 0
	quote := byte(0)
	for i := 0; i < len(value); i++ {
		c := value[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
		} else if c == ',' {
			parts = append(parts, value[start:i])
			start = i + 1
		}
	}
	parts = append(parts, value[start:])
	for _, part := range parts {
		if strings.TrimSpace(part) == "" {
			return false
		}
	}
	return true
}
