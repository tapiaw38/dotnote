package markdown

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/text/unicode/norm"
)

const (
	attrID      = "dn-id"
	attrSlug    = "dn-slug"
	attrText    = "dn-text"
	attrLine    = "dn-line"
	attrInvalid = "dn-invalid"
)

func headingInfo(h *ast.Heading) Heading {
	id, _ := h.AttributeString(attrID)
	txt, _ := h.AttributeString(attrText)
	line, _ := h.AttributeString(attrLine)
	return Heading{ID: id.(string), Text: txt.(string), Line: line.(int), Level: h.Level}
}

var slugRun = regexp.MustCompile(`[^\p{L}\p{N}_-]+`)

func slugify(text string) string {
	s := strings.ToLower(norm.NFKC.String(text))
	s = slugRun.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "heading"
	}
	return s
}

type headingTransformer struct{}

func (headingTransformer) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	source := reader.Source()
	counts := map[string]int{}
	used := map[string]bool{}
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		h, ok := n.(*ast.Heading)
		if !ok || !entering {
			return ast.WalkContinue, nil
		}
		txt := strings.TrimSpace(plainText(h, source))
		slug := slugify(txt)
		suffix := counts[slug]
		var id string
		for {
			suffix++
			id = slug
			if suffix != 1 {
				id = slug + "-" + itoa(suffix)
			}
			if !used[id] {
				break
			}
		}
		counts[slug] = suffix
		used[id] = true
		if txt == "" {
			txt = "Untitled heading"
		}
		h.SetAttributeString(attrID, id)
		h.SetAttributeString(attrText, txt)
		if _, ok := h.AttributeString(attrLine); !ok && h.Lines().Len() > 0 {
			h.SetAttributeString(attrLine, 1+bytes.Count(source[:h.Lines().At(0).Start], []byte("\n")))
		}
		return ast.WalkSkipChildren, nil
	})
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var d []byte
	for ; n > 0; n /= 10 {
		d = append([]byte{byte('0' + n%10)}, d...)
	}
	return string(d)
}

func renderHeading(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	h := n.(*ast.Heading)
	if entering {
		info := headingInfo(h)
		_, _ = w.WriteString("<h" + itoa(h.Level) + ` id="dn-heading-` + info.ID + `" data-heading="` + info.ID + `">`)
	} else {
		_, _ = w.WriteString("</h" + itoa(h.Level) + ">\n")
	}
	return ast.WalkContinue, nil
}
