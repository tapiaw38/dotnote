package markdown

import (
	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"
)

type nodeRenderer struct{}

func (nodeRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindHeading, renderHeading)
	reg.Register(ast.KindBlockquote, renderBlockquote)
	reg.Register(ast.KindFencedCodeBlock, renderFencedCode)
	reg.Register(ast.KindText, renderText)
	reg.Register(ast.KindString, renderString)
	reg.Register(ast.KindRawHTML, renderRawHTML)
	reg.Register(ast.KindLink, renderLink)
	reg.Register(ast.KindImage, renderImage)
	reg.Register(extast.KindStrikethrough, renderStrikethrough)
	reg.Register(extast.KindTaskCheckBox, renderCheckbox)
	reg.Register(kindTaskDone, renderTaskDone)
	reg.Register(kindMathInline, renderMathInline)
	reg.Register(kindMathBlock, renderMathBlock)
	reg.Register(kindCommentBlock, renderCommentBlock)
	reg.Register(kindCommentInline, renderCommentInline)
	reg.Register(kindTagSpan, renderTagSpan)
}

func escape(w util.BufWriter, b []byte) {
	_, _ = w.Write(util.EscapeHTML(b))
}

func renderText(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	t := n.(*ast.Text)
	segment := t.Segment
	value := segment.Value(source)
	if t.IsRaw() {
		escape(w, value)
	} else {
		html.NewWriter().Write(w, []byte(curlyLeftovers(replacements(value))))
	}
	switch {
	case t.HardLineBreak():
		_, _ = w.WriteString("<br>\n")
	case t.SoftLineBreak():
		_ = w.WriteByte('\n')
	}
	return ast.WalkContinue, nil
}

func renderString(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	str := n.(*ast.String)
	switch {
	case str.IsCode():
		_, _ = w.Write(str.Value)
	case str.IsRaw():
		escape(w, str.Value)
	default:
		html.NewWriter().Write(w, []byte(replacements(str.Value)))
	}
	return ast.WalkContinue, nil
}

func renderRawHTML(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		raw := n.(*ast.RawHTML)
		for i := 0; i < raw.Segments.Len(); i++ {
			seg := raw.Segments.At(i)
			escape(w, seg.Value(source))
		}
	}
	return ast.WalkSkipChildren, nil
}

func attr(b []byte) string {
	return string(util.EscapeHTML(b))
}

func renderStrikethrough(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		_, _ = w.WriteString("<s>")
	} else {
		_, _ = w.WriteString("</s>")
	}
	return ast.WalkContinue, nil
}
