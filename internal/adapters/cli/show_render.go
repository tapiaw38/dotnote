package cli

import (
	"fmt"
	"strings"

	"dotnote/internal/adapters/markdown"
	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
)

func renderShow(title, body string, width int) string {
	source := []byte(safeOutput(body))
	doc := markdown.New().ParseTerminal(source)
	var out strings.Builder
	if title != "" {
		out.WriteString("# " + wrapText(safeOutput(title), width-2) + "\n\n")
	}
	renderBlocks(&out, doc, source, width)
	return strings.TrimRight(out.String(), "\n") + "\n"
}

func renderBlocks(out *strings.Builder, parent ast.Node, source []byte, width int) {
	for node := parent.FirstChild(); node != nil; node = node.NextSibling() {
		switch value := node.(type) {
		case *ast.Heading:
			prefix := strings.Repeat("#", value.Level) + " "
			out.WriteString(prefix + wrapText(inlineChildren(node, source), width-len(prefix)) + "\n\n")
		case *ast.Paragraph, *ast.TextBlock:
			out.WriteString(wrapText(inlineChildren(node, source), width) + "\n\n")
		case *ast.FencedCodeBlock:
			if language := value.Language(source); len(language) > 0 {
				fmt.Fprintf(out, "[%s]\n", language)
			}
			renderCode(out, node, source)
		case *ast.CodeBlock:
			renderCode(out, node, source)
		case *ast.List:
			renderList(out, value, source, width)
		case *extast.Table:
			out.WriteString(renderTable(node, source) + "\n")
		case *ast.ThematicBreak:
			out.WriteString("----\n\n")
		case *ast.Blockquote:
			var inner strings.Builder
			renderBlocks(&inner, node, source, width-2)
			for _, line := range strings.Split(strings.TrimRight(inner.String(), "\n"), "\n") {
				out.WriteString("> " + line + "\n")
			}
			out.WriteByte('\n')
		case *ast.HTMLBlock:
			renderCode(out, node, source)
		default:
			if text, ok := node.(terminalText); ok {
				out.WriteString(text.TerminalText() + "\n\n")
			} else {
				renderBlocks(out, node, source, width)
			}
		}
	}
}

func renderCode(out *strings.Builder, node ast.Node, source []byte) {
	for i := 0; i < node.Lines().Len(); i++ {
		line := node.Lines().At(i)
		out.Write(line.Value(source))
	}
	out.WriteString("\n\n")
}

func renderList(out *strings.Builder, list *ast.List, source []byte, width int) {
	index := list.Start
	for item := list.FirstChild(); item != nil; item = item.NextSibling() {
		prefix := "- "
		if list.IsOrdered() {
			prefix = fmt.Sprintf("%d. ", index)
			index++
		}
		var inner strings.Builder
		renderBlocks(&inner, item, source, width-len(prefix))
		lines := strings.Split(strings.TrimSpace(inner.String()), "\n")
		for i, line := range lines {
			if i == 0 {
				out.WriteString(prefix)
			} else {
				out.WriteString(strings.Repeat(" ", len(prefix)))
			}
			out.WriteString(line + "\n")
		}
	}
	out.WriteByte('\n')
}
