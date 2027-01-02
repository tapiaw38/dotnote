package markdown

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"
)

var mermaidWidthToken = regexp.MustCompile(`(?i)^w:(\d{1,4})(%?)$`)

func mermaidWidth(info []byte) string {
	for _, field := range strings.Fields(string(info)) {
		match := mermaidWidthToken.FindStringSubmatch(field)
		if match == nil {
			continue
		}
		value, err := strconv.Atoi(match[1])
		if err != nil || value <= 0 || match[2] == "%" && value > 100 {
			continue
		}
		return match[1] + match[2]
	}
	return ""
}

func sourceSpanAttr(n ast.Node) string {
	start, okStart := n.AttributeString("dn-md-start")
	end, okEnd := n.AttributeString("dn-md-end")
	if !okStart || !okEnd {
		return ""
	}
	from, okFrom := start.(int)
	to, okTo := end.(int)
	if !okFrom || !okTo {
		return ""
	}
	return ` data-md-start="` + strconv.Itoa(from) + `" data-md-end="` + strconv.Itoa(to) + `"`
}

func markSourceSpan(n ast.Node, cursor *offsetCursor, start, end int) {
	from, okFrom := cursor.originalAt(start)
	to, okTo := cursor.originalAt(end)
	if !okFrom || !okTo || to < from {
		return
	}
	utfStart, okStart := cursor.utf16At(from)
	utfEnd, okEnd := cursor.utf16At(to)
	if !okStart || !okEnd || utfEnd < utfStart {
		return
	}
	n.SetAttributeString("dn-md-start", utfStart)
	n.SetAttributeString("dn-md-end", utfEnd)
}
