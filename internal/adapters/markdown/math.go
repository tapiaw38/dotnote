package markdown

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

type mathInline struct {
	ast.BaseInline
	value string
}

var kindMathInline = ast.NewNodeKind("DotnoteMathInline")

func (n *mathInline) Kind() ast.NodeKind { return kindMathInline }

func (n *mathInline) Dump(s []byte, l int) { ast.DumpHelper(n, s, l, nil, nil) }

func (n *mathInline) TerminalText() string { return "$" + n.value + "$" }

type mathBlock struct {
	ast.BaseBlock
	value  string
	parts  []string
	closed bool
}

var kindMathBlock = ast.NewNodeKind("DotnoteMathBlock")

func (n *mathBlock) Kind() ast.NodeKind { return kindMathBlock }

func (n *mathBlock) Dump(s []byte, l int) { ast.DumpHelper(n, s, l, nil, nil) }

func (n *mathBlock) TerminalText() string { return "$$\n" + n.value + "\n$$" }

type mathBlockParser struct{}

func (mathBlockParser) Trigger() []byte { return []byte{'$'} }

func (mathBlockParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	line, _ := reader.PeekLine()
	offset := pc.BlockOffset()
	if offset < 0 || !bytes.HasPrefix(line[offset:], []byte("$$")) {
		return nil, parser.NoChildren
	}
	node := &mathBlock{}
	node.consume(reader, offset+2)
	return node, parser.NoChildren
}

func (mathBlockParser) Continue(node ast.Node, reader text.Reader, pc parser.Context) parser.State {
	block := node.(*mathBlock)
	if block.closed {
		return parser.Close
	}
	block.consume(reader, 0)
	return parser.Continue | parser.NoChildren
}

func (mathBlockParser) Close(node ast.Node, reader text.Reader, pc parser.Context) {
	block := node.(*mathBlock)
	block.value = strings.TrimSpace(strings.Join(block.parts, "\n"))
}

func (n *mathBlock) consume(reader text.Reader, skip int) {
	line, segment := reader.PeekLine()
	content := line[skip:]
	if end := bytes.Index(content, []byte("$$")); end >= 0 {
		n.closed = true
		if end > 0 {
			n.parts = append(n.parts, strings.TrimSpace(string(content[:end])))
		}
		tail := text.NewSegment(segment.Start-segment.Padding+skip+end+2, segment.Stop)
		tail = tail.TrimLeftSpace(reader.Source())
		tail = tail.TrimRightSpace(reader.Source())
		if tail.Len() > 0 {
			n.Lines().Append(tail)
		}
	} else {
		n.parts = append(n.parts, strings.TrimSpace(string(content)))
	}
	reader.AdvanceToEOL()
}

func (mathBlockParser) CanInterruptParagraph() bool { return true }

func (mathBlockParser) CanAcceptIndentedLine() bool { return false }

type mathParser struct{}

func (mathParser) Trigger() []byte { return []byte{'$'} }

func (mathParser) Parse(parent ast.Node, reader text.Reader, _ parser.Context) ast.Node {
	line, _ := reader.PeekLine()
	if len(line) < 3 || line[0] != '$' || line[1] == '$' {
		return nil
	}
	for i := 1; i < len(line); i++ {
		if line[i] == '\\' {
			i++
			continue
		}
		if line[i] == '$' {
			if i == 1 {
				return nil
			}
			value := string(line[1:i])
			reader.Advance(i + 1)
			return &mathInline{value: value}
		}
	}
	return nil
}

func renderMathInline(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	value := n.(*mathInline).value
	_, _ = w.WriteString(`<span class="math" data-tex="` + attr([]byte(value)) + `">$` + attr([]byte(value)) + `$</span>`)
	return ast.WalkSkipChildren, nil
}

func renderMathBlock(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		value := n.(*mathBlock).value
		_, _ = w.WriteString(`<div class="math display" data-tex="` + attr([]byte(value)) + `">$$` + attr([]byte(value)) + `$$</div>` + "\n")
	}
	return renderTrailingText(w, n, entering), nil
}
