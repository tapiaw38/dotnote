package markdown

import (
	"bytes"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var (
	commentOpener = []byte("<!--")
	commentCloser = []byte("-->")
)

const commentCloserSearchStart = 2

type commentInline struct{ ast.BaseInline }

var kindCommentInline = ast.NewNodeKind("DotnoteCommentInline")

func (n *commentInline) Kind() ast.NodeKind { return kindCommentInline }

func (n *commentInline) Dump(s []byte, l int) { ast.DumpHelper(n, s, l, nil, nil) }

type unclosedSearch struct {
	parent ast.Node
	until  int
}

func (s *unclosedSearch) covers(parent ast.Node, start int) bool {
	return s.parent == parent && start < s.until
}

var (
	unclosedBlockKey  = parser.NewContextKey()
	unclosedInlineKey = parser.NewContextKey()
)

func unclosed(pc parser.Context, key parser.ContextKey) *unclosedSearch {
	return pc.ComputeIfAbsent(key, func() any { return &unclosedSearch{} }).(*unclosedSearch)
}

type commentParser struct{}

func (commentParser) Trigger() []byte { return []byte{'<'} }

func (commentParser) Parse(parent ast.Node, reader text.Reader, pc parser.Context) ast.Node {
	line, segment := reader.PeekLine()
	if !bytes.HasPrefix(line, commentOpener) {
		return nil
	}
	failed := unclosed(pc, unclosedInlineKey)
	if failed.covers(parent, segment.Start) {
		return nil
	}
	savedLine, savedPosition := reader.Position()
	skip := commentCloserSearchStart
	searched := segment.Stop
	for line != nil {
		if i := bytes.Index(line[skip:], commentCloser); i >= 0 {
			reader.Advance(skip + i + len(commentCloser))
			return &commentInline{}
		}
		skip, searched = 0, segment.Stop
		reader.AdvanceLine()
		line, segment = reader.PeekLine()
	}
	failed.parent, failed.until = parent, searched
	reader.SetPosition(savedLine, savedPosition)
	return nil
}

func renderCommentInline(util.BufWriter, []byte, ast.Node, bool) (ast.WalkStatus, error) {
	return ast.WalkSkipChildren, nil
}
