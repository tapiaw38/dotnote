package cli

import (
	"strings"

	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/util"
)

type terminalText interface{ TerminalText() string }

func inlineText(node ast.Node, source []byte) string {
	if value, ok := node.(terminalText); ok {
		return value.TerminalText()
	}
	switch value := node.(type) {
	case *ast.Text:
		text := string(util.ResolveNumericReferences(util.ResolveEntityNames(util.UnescapePunctuations(value.Segment.Value(source)))))
		if value.SoftLineBreak() || value.HardLineBreak() {
			text += " "
		}
		return text
	case *ast.String:
		return string(value.Value)
	case *extast.TaskCheckBox:
		if value.IsChecked {
			return "[x] "
		}
		return "[ ] "
	case *ast.Image:
		return "[Image: " + inlineChildren(node, source) + " (" + string(value.Destination) + ")]"
	case *ast.CodeSpan:
		return "`" + inlineChildren(node, source) + "`"
	case *ast.Link:
		label := inlineChildren(node, source)
		if label == string(value.Destination) {
			return label
		}
		return label + " (" + string(value.Destination) + ")"
	case *ast.RawHTML:
		var out strings.Builder
		for i := 0; i < value.Segments.Len(); i++ {
			segment := value.Segments.At(i)
			out.Write(segment.Value(source))
		}
		return out.String()
	default:
		return inlineChildren(node, source)
	}
}

func inlineChildren(node ast.Node, source []byte) string {
	var out strings.Builder
	for child := node.FirstChild(); child != nil; child = child.NextSibling() {
		out.WriteString(inlineText(child, source))
	}
	return out.String()
}
