package markdown

import (
	"bytes"

	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var (
	commentOpener = []byte("<!--")
	commentCloser = []byte("-->")
)

const commentCloserSearchStart = 2

type commentBlock struct {
	ast.BaseBlock
	closerEnd int
	closed    bool
}

var kindCommentBlock = ast.NewNodeKind("DotnoteCommentBlock")

func (n *commentBlock) Kind() ast.NodeKind   { return kindCommentBlock }
func (n *commentBlock) Dump(s []byte, l int) { ast.DumpHelper(n, s, l, nil, nil) }

type commentInline struct{ ast.BaseInline }

var kindCommentInline = ast.NewNodeKind("DotnoteCommentInline")

func (n *commentInline) Kind() ast.NodeKind   { return kindCommentInline }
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

type commentBlockParser struct{}

func (commentBlockParser) Trigger() []byte { return []byte{'<'} }

func (commentBlockParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	line, segment := reader.PeekLine()
	offset := pc.BlockOffset()
	if offset < 0 || !bytes.HasPrefix(line[offset:], commentOpener) {
		return nil, parser.NoChildren
	}
	start := segment.Start + offset - segment.Padding
	failed := unclosed(pc, unclosedBlockKey)
	if failed.covers(parent, start) {
		return nil, parser.NoChildren
	}
	closerEnd, searched := findCommentCloser(reader.Source(), start+commentCloserSearchStart, parent)
	if closerEnd < 0 {
		failed.parent, failed.until = parent, searched
		return nil, parser.NoChildren
	}
	node := &commentBlock{closerEnd: closerEnd}
	node.consume(reader)
	return node, parser.NoChildren
}

func (commentBlockParser) Continue(node ast.Node, reader text.Reader, _ parser.Context) parser.State {
	comment := node.(*commentBlock)
	if comment.closed {
		return parser.Close
	}
	comment.consume(reader)
	return parser.Continue | parser.NoChildren
}

func (commentBlockParser) Close(ast.Node, text.Reader, parser.Context) {}
func (commentBlockParser) CanInterruptParagraph() bool                 { return true }
func (commentBlockParser) CanAcceptIndentedLine() bool                 { return false }

func (n *commentBlock) consume(reader text.Reader) {
	_, segment := reader.PeekLine()
	if n.closerEnd <= segment.Stop {
		n.closed = true
		tail := text.NewSegment(n.closerEnd, segment.Stop)
		tail = tail.TrimLeftSpace(reader.Source())
		tail = tail.TrimRightSpace(reader.Source())
		if tail.Len() > 0 {
			n.Lines().Append(tail)
		}
	}
	reader.AdvanceToEOL()
}

func findCommentCloser(source []byte, from int, parent ast.Node) (closerEnd, searched int) {
	containers := containerChain(parent)
	for lineStart := from; lineStart < len(source); {
		lineEnd := len(source)
		if i := bytes.IndexByte(source[lineStart:], '\n'); i >= 0 {
			lineEnd = lineStart + i + 1
		}
		content := source[lineStart:lineEnd]
		if lineStart != from {
			inside, ok := stripContainers(content, containers)
			if !ok {
				return -1, lineStart
			}
			content = inside
		}
		if i := bytes.Index(content, commentCloser); i >= 0 {
			return lineEnd - len(content) + i + len(commentCloser), lineEnd
		}
		lineStart = lineEnd
	}
	return -1, len(source)
}

func containerChain(node ast.Node) []ast.Node {
	var chain []ast.Node
	for ; node != nil; node = node.Parent() {
		chain = append([]ast.Node{node}, chain...)
	}
	return chain
}

const footnoteIndent = 4

func stripContainers(line []byte, containers []ast.Node) ([]byte, bool) {
	for _, container := range containers {
		ok := true
		switch node := container.(type) {
		case *ast.Blockquote:
			line, ok = stripQuoteMarker(line)
		case *ast.ListItem:
			line, ok = stripIndent(line, node.Offset)
		case *extast.Footnote:
			line, ok = stripIndent(line, footnoteIndent)
		}
		if !ok {
			return nil, false
		}
	}
	return line, true
}

func stripQuoteMarker(line []byte) ([]byte, bool) {
	rest := bytes.TrimLeft(line, " ")
	if len(line)-len(rest) > 3 || len(rest) == 0 || rest[0] != '>' {
		return nil, false
	}
	rest = rest[1:]
	if len(rest) > 0 && (rest[0] == ' ' || rest[0] == '\t') {
		rest = rest[1:]
	}
	return rest, true
}

func stripIndent(line []byte, width int) ([]byte, bool) {
	if util.IsBlank(line) {
		return line, true
	}
	position, _ := util.IndentPosition(line, 0, width)
	if position < 0 {
		return nil, false
	}
	return line[position:], true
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

func renderCommentBlock(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	return renderTrailingText(w, n, entering), nil
}

func renderTrailingText(w util.BufWriter, n ast.Node, entering bool) ast.WalkStatus {
	if !n.HasChildren() {
		return ast.WalkSkipChildren
	}
	if item, ok := n.Parent().(*ast.ListItem); ok {
		if list, ok := item.Parent().(*ast.List); ok && list.IsTight {
			return ast.WalkContinue
		}
	}
	if entering {
		_, _ = w.WriteString("<p>")
	} else {
		_, _ = w.WriteString("</p>\n")
	}
	return ast.WalkContinue
}

func renderCommentInline(util.BufWriter, []byte, ast.Node, bool) (ast.WalkStatus, error) {
	return ast.WalkSkipChildren, nil
}
