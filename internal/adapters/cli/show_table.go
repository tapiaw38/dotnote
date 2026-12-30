package cli

import (
	"strings"

	"github.com/rivo/uniseg"
	"github.com/yuin/goldmark/ast"
)

func renderTable(node ast.Node, source []byte) string {
	var rows [][]string
	var widths []int
	for row := node.FirstChild(); row != nil; row = row.NextSibling() {
		var cells []string
		for cell := row.FirstChild(); cell != nil; cell = cell.NextSibling() {
			value := strings.TrimSpace(inlineChildren(cell, source))
			cells = append(cells, value)
			if len(widths) < len(cells) {
				widths = append(widths, 0)
			}
			if width := uniseg.StringWidth(value); width > widths[len(cells)-1] {
				widths[len(cells)-1] = width
			}
		}
		rows = append(rows, cells)
	}
	var out strings.Builder
	for i, row := range rows {
		for j, width := range widths {
			value := ""
			if j < len(row) {
				value = row[j]
			}
			if j > 0 {
				out.WriteString(" | ")
			}
			out.WriteString(value)
			if j < len(widths)-1 {
				out.WriteString(strings.Repeat(" ", width-uniseg.StringWidth(value)))
			}
		}
		out.WriteByte('\n')
		if i == 0 {
			for j, width := range widths {
				if j > 0 {
					out.WriteString("-+-")
				}
				if width < 1 {
					width = 1
				}
				out.WriteString(strings.Repeat("-", width))
			}
			out.WriteByte('\n')
		}
	}
	return out.String()
}
