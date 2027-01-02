package markdown

import (
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/util"
)

var imageSizeToken = regexp.MustCompile(`(?i)^([wh]):(\d{1,4}%?)$`)

func parseImageAlt(raw string) (alt string, width, height string) {
	kept := make([]string, 0)
	for _, token := range strings.Fields(raw) {
		m := imageSizeToken.FindStringSubmatch(token)
		if m == nil {
			kept = append(kept, token)
			continue
		}
		value := m[2]
		if strings.EqualFold(m[1], "w") && width == "" {
			width = value
		} else if strings.EqualFold(m[1], "h") && height == "" {
			height = value
		}
	}
	return strings.Join(kept, " "), width, height
}

func renderImage(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	address, _ := n.AttributeString("dn-media")
	rawAlt := plainTextRaw(n, source)
	alt, width, height := parseImageAlt(rawAlt)
	if _, remote := n.AttributeString("dn-remote"); remote {
		_, _ = w.WriteString(`<span class="md-remote-image" data-src="` + attr([]byte(address.(string))) + `" data-width="` + attr([]byte(width)) + `" data-height="` + attr([]byte(height)) + `"` + sourceSpanAttr(n) + `>` + attr([]byte(alt)) + `</span>`)
		return ast.WalkSkipChildren, nil
	}
	_, _ = w.WriteString(`<img src="` + attr([]byte(address.(string))) + `" alt="` + attr([]byte(alt)) + `" loading="lazy"`)
	if width != "" {
		if strings.HasSuffix(width, "%") {
			_, _ = w.WriteString(` style="width:` + attr([]byte(width)) + `"`)
		} else {
			_, _ = w.WriteString(` width="` + attr([]byte(width)) + `"`)
		}
	}
	if height != "" {
		if strings.HasSuffix(height, "%") {
			if width == "" {
				_, _ = w.WriteString(` style="height:` + attr([]byte(height)) + `"`)
			}
		} else {
			_, _ = w.WriteString(` height="` + attr([]byte(height)) + `"`)
		}
	}
	if title := n.(*ast.Image).Title; len(title) > 0 {
		_, _ = w.WriteString(` title="` + attr(title) + `"`)
	}
	_, _ = w.WriteString(sourceSpanAttr(n))
	_ = w.WriteByte('>')
	return ast.WalkSkipChildren, nil
}
