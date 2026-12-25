package capture

import "strings"

const (
	maxFirstLineRunes = 80
	maxTitleRunes     = 180
	maxBodyBytes      = 1_000_000
	fallbackTitle     = "Quick note"
)

func truncate(value string, limit int) string {
	if runes := []rune(value); len(runes) > limit {
		return string(runes[:limit])
	}
	return value
}

func quickTitle(title, body string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		title = truncate(strings.TrimSpace(strings.SplitN(body, "\n", 2)[0]), maxFirstLineRunes)
	}
	if title == "" {
		title = fallbackTitle
	}
	return truncate(title, maxTitleRunes)
}
