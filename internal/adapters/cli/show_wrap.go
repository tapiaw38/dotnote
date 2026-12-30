package cli

import (
	"strings"

	"github.com/rivo/uniseg"
)

func wrapText(value string, width int) string {
	if width < 1 {
		width = 80
	}
	var out strings.Builder
	column := 0
	for _, word := range strings.Fields(value) {
		wordWidth := uniseg.StringWidth(word)
		if column > 0 {
			if column+1+wordWidth > width {
				out.WriteByte('\n')
				column = 0
			} else {
				out.WriteByte(' ')
				column++
			}
		}
		graphemes := uniseg.NewGraphemes(word)
		for graphemes.Next() {
			w := graphemes.Width()
			if column > 0 && column+w > width {
				out.WriteByte('\n')
				column = 0
			}
			out.WriteString(graphemes.Str())
			column += w
		}
	}
	return out.String()
}
