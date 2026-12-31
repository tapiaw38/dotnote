package cli

import (
	"fmt"
	"strings"

	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/util"
)

const hardBreak = "\x1f"

type terminalText interface{ TerminalText() string }

func decodedText(value []byte) string {
	return safeOutput(string(util.ResolveNumericReferences(util.ResolveEntityNames(util.UnescapePunctuations(value)))))
}

func inlineText(node ast.Node, source []byte, style showStyle) string {
	if value, ok := node.(terminalText); ok {
		return safeOutput(value.TerminalText())
	}
	switch value := node.(type) {
	case *ast.Text:
		text := safeOutput(string(value.Segment.Value(source)))
		if !value.IsRaw() {
			text = decodedText(value.Segment.Value(source))
		}
		if value.HardLineBreak() {
			return text + hardBreak
		}
		if value.SoftLineBreak() {
			text += " "
		}
		return text
	case *ast.String:
		return safeOutput(string(value.Value))
	case *extast.TaskCheckBox:
		if value.IsChecked {
			return "✓ "
		}
		return "☐ "
	case *ast.Image:
		return "[Image: " + inlineChildren(node, source, style) + " (" + decodedText(value.Destination) + ")]"
	case *ast.CodeSpan:
		return style.apply("36", inlineChildren(node, source, style))
	case *ast.Emphasis:
		code := "3"
		if value.Level == 2 {
			code = "1"
		}
		return style.apply(code, inlineChildren(node, source, style))
	case *ast.Link:
		label := inlineChildren(node, source, style)
		destination := decodedText(value.Destination)
		if stripStyles(label) == destination {
			return style.apply("4", label)
		}
		return style.apply("4", label) + " (" + destination + ")"
	case *ast.AutoLink:
		return style.apply("4", safeOutput(string(value.Label(source))))
	case *extast.FootnoteLink:
		return footnoteLabel(value.Index)
	case *ast.RawHTML:
		var out strings.Builder
		for i := 0; i < value.Segments.Len(); i++ {
			segment := value.Segments.At(i)
			out.Write(segment.Value(source))
		}
		return safeOutput(out.String())
	default:
		return inlineChildren(node, source, style)
	}
}

func footnoteLabel(index int) string { return fmt.Sprintf("[%d]", index) }

func inlineChildren(node ast.Node, source []byte, style showStyle) string {
	var out strings.Builder
	for child := node.FirstChild(); child != nil; child = child.NextSibling() {
		out.WriteString(inlineText(child, source, style))
	}
	return out.String()
}
