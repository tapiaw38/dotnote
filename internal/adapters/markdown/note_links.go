package markdown

import (
	"bytes"
	"net/url"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

const lineContextRunes = 200

type NoteLink struct {
	TargetID string
	Line     int
	Text     string
}

func (a *Adapter) NoteLinks(src string) []NoteLink {
	source := []byte(newlines.Replace(src))
	links := []NoteLink{}
	_ = ast.Walk(a.md.Parser().Parse(text.NewReader(source)), func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		link, ok := n.(*ast.Link)
		if !ok || !entering {
			return ast.WalkContinue, nil
		}
		if id := linkedNoteID(link); id != "" {
			position := min(max(link.Pos(), 0), len(source))
			links = append(links, NoteLink{TargetID: id, Line: 1 + bytes.Count(source[:position], []byte("\n")), Text: lineAround(source, position)})
		}
		return ast.WalkContinue, nil
	})
	return links
}

func linkedNoteID(link *ast.Link) string {
	decoded, err := url.PathUnescape(normalizeLink(string(link.Destination)))
	if err != nil {
		return ""
	}
	match := noteLink.FindStringSubmatch(decoded)
	if match == nil {
		return ""
	}
	return strings.ToLower(match[1])
}

func canonicalNoteLink(dest string) string {
	if len(dest) < 10 || !strings.EqualFold(dest[:8], "dotnote:") {
		return dest
	}
	address, fragment, _ := strings.Cut(dest[8:], "#")
	short := strings.TrimSuffix(strings.TrimPrefix(address, "//"), "/")
	if short == address || !validLink(dest) {
		return dest
	}
	if fragment != "" {
		fragment = "#" + fragment
	}
	return "dotnote:" + short + fragment
}

func lineAround(source []byte, position int) string {
	start := bytes.LastIndexByte(source[:position], '\n') + 1
	end := len(source)
	if i := bytes.IndexByte(source[position:], '\n'); i >= 0 {
		end = position + i
	}
	before, after := []rune(string(source[start:position])), []rune(string(source[position:end]))
	prefix, suffix := "", ""
	if len(before) > lineContextRunes/4 {
		before, prefix = before[len(before)-lineContextRunes/4:], "…"
	}
	if len(after) > lineContextRunes {
		after, suffix = after[:lineContextRunes], "…"
	}
	return prefix + strings.TrimSpace(string(before)+string(after)) + suffix
}
