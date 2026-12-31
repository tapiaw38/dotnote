package cli

import (
	"fmt"
	"strings"

	"dotnote/internal/adapters/markdown"
	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
)

func renderShow(title, metadata, body string, width int, style showStyle, link string) string {
	source := []byte(body)
	doc := markdown.New().ParseTerminal(source)
	var out strings.Builder
	if title != "" {
		out.WriteString(style.apply("1", wrapText(singleLine(title), width)) + "\n")
	}
	if metadata != "" {
		out.WriteString(style.apply("2", wrapText(singleLine(metadata), width)) + "\n")
	}
	if title != "" || metadata != "" {
		out.WriteByte('\n')
	}
	renderBlocks(&out, doc, source, width, style, link)
	return strings.TrimRight(out.String(), "\n") + "\n"
}

func renderBlocks(out *strings.Builder, parent ast.Node, source []byte, width int, style showStyle, link string) {
	for node := parent.FirstChild(); node != nil; node = node.NextSibling() {
		switch value := node.(type) {
		case *ast.Heading:
			out.WriteString(style.apply("1", wrapText(inlineChildren(node, source, style), width)) + "\n\n")
		case *ast.Paragraph, *ast.TextBlock:
			out.WriteString(wrapText(inlineChildren(node, source, style), width) + "\n\n")
		case *ast.FencedCodeBlock:
			if language := value.Language(source); len(language) > 0 {
				if strings.EqualFold(string(language), "mermaid") {
					renderMermaid(out, node, source, width, style, link)
					continue
				}
				fmt.Fprintf(out, "[%s]\n", decodedText(language))
			}
			renderCode(out, node, source, style)
		case *ast.CodeBlock:
			renderCode(out, node, source, style)
		case *ast.List:
			renderList(out, value, source, width, style, link)
		case *extast.Table:
			out.WriteString(renderTable(node, source, style) + "\n")
		case *ast.ThematicBreak:
			out.WriteString("----\n\n")
		case *ast.Blockquote:
			var inner strings.Builder
			if title := markdown.AlertTitle(node); title != "" {
				inner.WriteString(style.apply("1", title) + "\n")
			}
			renderBlocks(&inner, node, source, width-2, style, link)
			for _, line := range strings.Split(strings.TrimRight(inner.String(), "\n"), "\n") {
				out.WriteString("> " + line + "\n")
			}
			out.WriteByte('\n')
		case *extast.Footnote:
			prefix := footnoteLabel(value.Index) + " "
			var inner strings.Builder
			renderBlocks(&inner, node, source, width-len(prefix), style, link)
			writeIndented(out, prefix, inner.String())
			out.WriteByte('\n')
		case *ast.HTMLBlock:
			renderCode(out, node, source, style)
		default:
			if text, ok := node.(terminalText); ok {
				out.WriteString(safeOutput(text.TerminalText()) + "\n\n")
			} else {
				renderBlocks(out, node, source, width, style, link)
			}
		}
	}
}

func renderCode(out *strings.Builder, node ast.Node, source []byte, style showStyle) {
	for i := 0; i < node.Lines().Len(); i++ {
		line := node.Lines().At(i)
		out.WriteString(style.apply("36", safeOutput(string(line.Value(source)))))
	}
	out.WriteString("\n\n")
}

func renderList(out *strings.Builder, list *ast.List, source []byte, width int, style showStyle, link string) {
	index := list.Start
	for item := list.FirstChild(); item != nil; item = item.NextSibling() {
		prefix := "- "
		if list.IsOrdered() {
			prefix = fmt.Sprintf("%d. ", index)
			index++
		}
		var inner strings.Builder
		renderBlocks(&inner, item, source, width-len(prefix), style, link)
		writeIndented(out, prefix, inner.String())
	}
	out.WriteByte('\n')
}

func writeIndented(out *strings.Builder, prefix, content string) {
	for i, line := range strings.Split(strings.TrimSpace(content), "\n") {
		if i > 0 {
			prefix = strings.Repeat(" ", len(prefix))
		}
		out.WriteString(prefix + line + "\n")
	}
}
