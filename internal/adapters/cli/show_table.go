package cli

import (
	"strings"

	"github.com/yuin/goldmark/ast"
)

func renderTable(node ast.Node, source []byte, style showStyle) string {
	var rows [][]string
	var widths []int
	for row := node.FirstChild(); row != nil; row = row.NextSibling() {
		var cells []string
		for cell := row.FirstChild(); cell != nil; cell = cell.NextSibling() {
			value := strings.TrimSpace(inlineChildren(cell, source, style))
			cells = append(cells, value)
			if len(widths) < len(cells) {
				widths = append(widths, 0)
			}
			if width := displayWidth(value); width > widths[len(cells)-1] {
				widths[len(cells)-1] = width
			}
		}
		rows = append(rows, cells)
	}
	if len(widths) == 0 {
		return ""
	}
	var out strings.Builder
	tableBorder(&out, widths, "┌", "┬", "┐")
	for i, row := range rows {
		out.WriteString("│")
		for j, width := range widths {
			value := ""
			if j < len(row) {
				value = row[j]
			}
			out.WriteString(" " + value + strings.Repeat(" ", width-displayWidth(value)) + " │")
		}
		out.WriteByte('\n')
		if i == 0 {
			tableBorder(&out, widths, "├", "┼", "┤")
		}
	}
	tableBorder(&out, widths, "└", "┴", "┘")
	return out.String()
}

func tableBorder(out *strings.Builder, widths []int, left, middle, right string) {
	out.WriteString(left)
	for i, width := range widths {
		if i > 0 {
			out.WriteString(middle)
		}
		out.WriteString(strings.Repeat("─", width+2))
	}
	out.WriteString(right + "\n")
}
