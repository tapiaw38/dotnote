package markdown

import (
	"bytes"
	"slices"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var allowedTags = []string{"mark", "sub", "sup"}

type tagToken struct {
	ast.BaseInline
	name    string
	closing bool
	segment text.Segment
}

var kindTagToken = ast.NewNodeKind("DotnoteTagToken")

func (n *tagToken) Kind() ast.NodeKind   { return kindTagToken }
func (n *tagToken) Dump(s []byte, l int) { ast.DumpHelper(n, s, l, nil, nil) }

type tagSpan struct {
	ast.BaseInline
	name string
}

var kindTagSpan = ast.NewNodeKind("DotnoteTagSpan")

func (n *tagSpan) Kind() ast.NodeKind   { return kindTagSpan }
func (n *tagSpan) Dump(s []byte, l int) { ast.DumpHelper(n, s, l, nil, nil) }

type tagParser struct{}

func (tagParser) Trigger() []byte { return []byte{'<'} }

func (tagParser) Parse(_ ast.Node, reader text.Reader, _ parser.Context) ast.Node {
	line, segment := reader.PeekLine()
	for _, name := range allowedTags {
		for _, closing := range []bool{false, true} {
			literal := "<" + name + ">"
			if closing {
				literal = "</" + name + ">"
			}
			if bytes.HasPrefix(line, []byte(literal)) {
				reader.Advance(len(literal))
				return &tagToken{name: name, closing: closing, segment: segment.WithStop(segment.Start + len(literal))}
			}
		}
	}
	return nil
}

type tagTransformer struct{}

func (tagTransformer) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	var tokens []*tagToken
	var parents []ast.Node
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if token, ok := n.(*tagToken); ok && entering {
			tokens = append(tokens, token)
			if !slices.Contains(parents, token.Parent()) {
				parents = append(parents, token.Parent())
			}
		}
		return ast.WalkContinue, nil
	})
	paired := map[*tagToken]bool{}
	for _, parent := range parents {
		pairTags(parent, paired)
	}
	for _, token := range tokens {
		if !paired[token] {
			token.Parent().ReplaceChild(token.Parent(), token, ast.NewTextSegment(token.segment))
		}
	}
}

func pairTags(parent ast.Node, paired map[*tagToken]bool) {
	var open []*tagToken
	var pairs [][2]*tagToken
	for child := parent.FirstChild(); child != nil; child = child.NextSibling() {
		token, ok := child.(*tagToken)
		if !ok {
			continue
		}
		if !token.closing {
			open = append(open, token)
			continue
		}
		for i := len(open) - 1; i >= 0; i-- {
			if open[i].name == token.name {
				pairs = append(pairs, [2]*tagToken{open[i], token})
				open = open[:i]
				break
			}
		}
	}
	for _, pair := range pairs {
		wrapBetween(parent, pair[0], pair[1])
		paired[pair[0]], paired[pair[1]] = true, true
	}
}

func wrapBetween(parent ast.Node, opener, closer *tagToken) {
	span := &tagSpan{name: opener.name}
	for child := opener.NextSibling(); child != ast.Node(closer); child = opener.NextSibling() {
		span.AppendChild(span, child)
	}
	parent.ReplaceChild(parent, opener, span)
	parent.RemoveChild(parent, closer)
}

func renderTagSpan(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	name := n.(*tagSpan).name
	if entering {
		_, _ = w.WriteString("<" + name + ">")
	} else {
		_, _ = w.WriteString("</" + name + ">")
	}
	return ast.WalkContinue, nil
}
