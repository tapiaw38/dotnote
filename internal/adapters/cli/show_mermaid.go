package cli

import (
	"regexp"
	"strings"

	"github.com/rivo/uniseg"
	"github.com/yuin/goldmark/ast"
)

var mermaidEdge = regexp.MustCompile(`^\s*(.+?)\s*-->\s*(?:\|([^|]+)\|\s*)?(.+?)\s*$`)
var mermaidNode = regexp.MustCompile(`^([a-zA-Z0-9_]+)(?:\[([^\[\]]+)\]|\(([^()]+)\)|\{([^{}]+)\})?$`)

type diagramEdge struct{ from, label, to string }

func renderMermaid(out *strings.Builder, node ast.Node, source []byte, width int, style showStyle, link string) {
	var lines []string
	for i := 0; i < node.Lines().Len(); i++ {
		line := node.Lines().At(i)
		lines = append(lines, strings.TrimRight(safeOutput(string(line.Value(source))), "\r\n"))
	}
	heading := "Mermaid"
	if len(lines) > 0 {
		fields := strings.Fields(lines[0])
		if len(fields) > 0 {
			switch fields[0] {
			case "graph", "flowchart":
				heading += " · flowchart"
			case "sequenceDiagram", "classDiagram", "stateDiagram", "stateDiagram-v2", "erDiagram", "gantt", "pie", "mindmap":
				heading += " · " + fields[0]
			}
		}
	}
	out.WriteString(style.apply("1", heading) + "\n")
	if diagram, ok := flowchartRows(lines, width); ok {
		out.WriteString(style.apply("36", diagram))
	} else {
		for _, line := range lines {
			writeMermaidSourceLine(out, line, max(2, width-2), style)
		}
		if link != "" {
			out.WriteString("Open in Dotnote: " + link + "\n")
		}
	}
	out.WriteByte('\n')
}

func writeMermaidSourceLine(out *strings.Builder, line string, width int, style showStyle) {
	line = strings.ReplaceAll(line, "\t", "    ")
	graphemes := uniseg.NewGraphemes(line)
	start, columns := 0, 0
	for graphemes.Next() {
		if columns > 0 && columns+graphemes.Width() > width {
			end, _ := graphemes.Positions()
			out.WriteString("│ " + style.apply("36", line[start:end]) + "\n")
			start, columns = end, 0
		}
		columns += graphemes.Width()
	}
	out.WriteString("│ " + style.apply("36", line[start:]) + "\n")
}

func flowchartRows(lines []string, width int) (string, bool) {
	if len(lines) < 2 || len(lines) > 80 || width < 16 {
		return "", false
	}
	header := strings.Fields(lines[0])
	if len(header) != 2 || (header[0] != "flowchart" && header[0] != "graph") {
		return "", false
	}
	switch header[1] {
	case "LR", "RL", "TD", "TB", "BT":
	default:
		return "", false
	}
	labels := map[string]string{}
	var edges []diagramEdge
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) == "" {
			continue
		}
		match := mermaidEdge.FindStringSubmatch(line)
		if match == nil {
			return "", false
		}
		from, to := readMermaidNode(match[1], labels), readMermaidNode(match[3], labels)
		if from == "" || to == "" {
			return "", false
		}
		edges = append(edges, diagramEdge{from, strings.TrimSpace(match[2]), to})
	}
	var out strings.Builder
	for _, edge := range edges {
		left, right := labels[edge.from], labels[edge.to]
		arrow := " ──▶ "
		if edge.label != "" {
			arrow = " ── " + edge.label + " ──▶ "
		}
		if displayWidth(left)+displayWidth(arrow)+displayWidth(right)+8 > width {
			return "", false
		}
		gap := strings.Repeat(" ", displayWidth(arrow))
		leftBorder, rightBorder := strings.Repeat("─", displayWidth(left)+2), strings.Repeat("─", displayWidth(right)+2)
		out.WriteString("┌" + leftBorder + "┐" + gap + "┌" + rightBorder + "┐\n")
		out.WriteString("│ " + left + " │" + arrow + "│ " + right + " │\n")
		out.WriteString("└" + leftBorder + "┘" + gap + "└" + rightBorder + "┘\n")
	}
	return out.String(), len(edges) > 0
}

func readMermaidNode(value string, labels map[string]string) string {
	match := mermaidNode.FindStringSubmatch(value)
	if match == nil {
		return ""
	}
	id := match[1]
	for _, label := range match[2:] {
		if label != "" {
			labels[id] = singleLine(strings.Trim(label, `"`))
			return id
		}
	}
	if _, ok := labels[id]; !ok {
		labels[id] = id
	}
	return id
}
