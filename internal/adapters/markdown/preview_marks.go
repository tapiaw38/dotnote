package markdown

import (
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

var previewSourceKey = parser.NewContextKey()

type previewMarks struct{}

func (previewMarks) Transform(doc *ast.Document, reader text.Reader, context parser.Context) {
	original, ok := context.Get(previewSourceKey).(string)
	if !ok {
		return
	}
	normalized := string(reader.Source())
	cursor := &offsetCursor{original: original, normalized: normalized}
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch node := n.(type) {
		case *ast.Image:
			start := node.Pos()
			end, found := inlineImageEnd(reader.Source(), start)
			if found {
				markSourceSpan(node, cursor, start, end)
			}
		case *ast.FencedCodeBlock:
			if string(node.Language(reader.Source())) != "mermaid" {
				return ast.WalkContinue, nil
			}
			start, end, found := fenceOpening(reader.Source(), node)
			if found {
				markSourceSpan(node, cursor, start, end)
			}
		}
		return ast.WalkContinue, nil
	})
}
