package markdown

import (
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

func plainText(n ast.Node, source []byte) string {
	var b strings.Builder
	var walk func(ast.Node)
	walk = func(n ast.Node) {
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			switch v := c.(type) {
			case *ast.Text:
				b.WriteString(replacements(unescape(v.Segment.Value(source))))
			case *ast.String:
				b.Write(v.Value)
			case *ast.CodeSpan:
				for cc := v.FirstChild(); cc != nil; cc = cc.NextSibling() {
					if t, ok := cc.(*ast.Text); ok {
						b.Write(t.Segment.Value(source))
					}
				}
			case *ast.RawHTML:
				for i := 0; i < v.Segments.Len(); i++ {
					seg := v.Segments.At(i)
					b.Write(seg.Value(source))
				}
			default:
				walk(c)
			}
		}
	}
	walk(n)
	return b.String()
}

func unescape(b []byte) []byte {
	return util.ResolveEntityNames(util.UnescapePunctuations(b))
}

type mergeTextTransformer struct{}

func (mergeTextTransformer) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		for c := n.FirstChild(); c != nil; {
			cur, ok := c.(*ast.Text)
			next, nextOK := c.NextSibling().(*ast.Text)
			if !ok || !nextOK || cur.IsRaw() != next.IsRaw() || cur.SoftLineBreak() || cur.HardLineBreak() || cur.Segment.Stop != next.Segment.Start {
				c = c.NextSibling()
				continue
			}
			cur.Segment.Stop = next.Segment.Stop
			cur.SetSoftLineBreak(next.SoftLineBreak())
			cur.SetHardLineBreak(next.HardLineBreak())
			n.RemoveChild(n, next)
		}
		return ast.WalkContinue, nil
	})
}

func plainTextRaw(n ast.Node, source []byte) string {
	var b strings.Builder
	var walk func(ast.Node)
	walk = func(n ast.Node) {
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			switch v := c.(type) {
			case *ast.Text:
				b.Write(v.Segment.Value(source))
			case *ast.String:
				b.Write(v.Value)
			case *ast.CodeSpan:
				b.WriteByte('`')
				walk(v)
				b.WriteByte('`')
			default:
				walk(c)
			}
		}
	}
	walk(n)
	return b.String()
}
