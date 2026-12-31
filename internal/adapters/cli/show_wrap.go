package cli

import (
	"strings"

	"github.com/rivo/uniseg"
)

func wrapText(value string, width int) string {
	lines := strings.Split(value, hardBreak)
	for i, line := range lines {
		lines[i] = wrapLine(line, width)
	}
	return strings.Join(lines, "\n")
}

func wrapLine(value string, width int) string {
	if width < 1 {
		width = 80
	}
	var out strings.Builder
	column := 0
	for _, word := range strings.Fields(value) {
		wordWidth := displayWidth(word)
		if column > 0 {
			if column+1+wordWidth > width {
				out.WriteByte('\n')
				column = 0
			} else {
				out.WriteByte(' ')
				column++
			}
		}
		for len(word) > 0 {
			if strings.HasPrefix(word, "\x1b[") {
				if end := strings.IndexByte(word, 'm'); end >= 0 {
					out.WriteString(word[:end+1])
					word = word[end+1:]
					continue
				}
			}
			end := strings.IndexByte(word, '\x1b')
			if end < 0 {
				end = len(word)
			}
			if end == 0 {
				word = word[1:]
				continue
			}
			graphemes := uniseg.NewGraphemes(word[:end])
			for graphemes.Next() {
				w := graphemes.Width()
				if column > 0 && column+w > width {
					out.WriteByte('\n')
					column = 0
				}
				out.WriteString(graphemes.Str())
				column += w
			}
			word = word[end:]
		}
	}
	return out.String()
}
