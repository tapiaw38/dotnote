package markdown

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

const attrAlert = "dn-alert"

var alertMarker = regexp.MustCompile(`(?i)^\[!(note|tip|important|warning|caution)\]$`)

type alertTransformer struct{}

func (alertTransformer) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if quote, ok := n.(*ast.Blockquote); ok && entering {
			markAlert(quote, reader.Source())
		}
		return ast.WalkContinue, nil
	})
}

func markAlert(quote *ast.Blockquote, source []byte) {
	first, ok := quote.FirstChild().(*ast.Paragraph)
	if !ok || first.Lines().Len() == 0 {
		return
	}
	line := first.Lines().At(0)
	match := alertMarker.FindSubmatch(bytes.TrimSpace(line.Value(source)))
	if match == nil {
		return
	}
	for child := first.FirstChild(); child != nil; child = first.FirstChild() {
		content, ok := child.(*ast.Text)
		if !ok || content.Segment.Start >= line.Stop {
			break
		}
		first.RemoveChild(first, child)
	}
	if first.FirstChild() == nil {
		quote.RemoveChild(quote, first)
	}
	quote.SetAttributeString(attrAlert, strings.ToLower(string(match[1])))
}

func AlertTitle(n ast.Node) string {
	kind, ok := n.AttributeString(attrAlert)
	if !ok {
		return ""
	}
	name := kind.(string)
	return strings.ToUpper(name[:1]) + name[1:]
}

func renderBlockquote(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	kind, isAlert := n.AttributeString(attrAlert)
	switch {
	case isAlert && entering:
		name := kind.(string)
		_, _ = w.WriteString(`<div class="md-alert md-alert-` + name + `" role="note">` + "\n" + `<p class="md-alert-title">` + AlertTitle(n) + "</p>\n")
	case isAlert:
		_, _ = w.WriteString("</div>\n")
	case entering:
		_, _ = w.WriteString("<blockquote>\n")
	default:
		_, _ = w.WriteString("</blockquote>\n")
	}
	return ast.WalkContinue, nil
}
