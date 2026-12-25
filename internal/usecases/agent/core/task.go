package core

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

var (
	lineBreak  = regexp.MustCompile(`\r\n|\r|\n`)
	taskPrefix = regexp.MustCompile(`^[ \t]*(?:[-+*]|\d{1,9}[.)])[ \t]+`)
	checkbox   = regexp.MustCompile(`^\[([ xX])\]`)
	newlines   = strings.NewReplacer("\r\n", "\n", "\r", "\n")
)

func isJSSpace(r rune) bool { return unicode.IsSpace(r) || r == 0xFEFF }

func SetTaskChecked(body string, line int, checked bool) (string, error) {
	if line < 1 {
		return "", ErrTaskArguments
	}
	spans := lineBreak.FindAllStringIndex(body, -1)
	var lines, seps []string
	last := 0
	for _, s := range spans {
		lines = append(lines, body[last:s[0]])
		seps = append(seps, body[s[0]:s[1]])
		last = s[1]
	}
	lines = append(lines, body[last:])
	seps = append(seps, "")
	if line > len(lines) {
		return "", ErrTaskLine
	}
	current := lines[line-1]
	prefix := taskPrefix.FindString(current)
	rest := current[len(prefix):]
	existing := ""
	if prefix != "" {
		if m := checkbox.FindStringSubmatch(rest); m != nil && (len(rest) == 3 || rest[3] == ' ' || rest[3] == '\t') {
			existing = m[1]
			rest = rest[3:]
		}
	}
	if prefix == "" || strings.TrimFunc(rest, isJSSpace) == "" || listItemsStartingAt(body, line) != 1 {
		return "", ErrTaskLine
	}
	if existing != "" && checked == (existing != " ") {
		return "", ErrTaskSame
	}
	mark := " "
	if checked {
		mark = "x"
	}
	separator := ""
	if existing == "" {
		separator = " "
	}
	lines[line-1] = prefix + "[" + mark + "]" + separator + rest
	var out strings.Builder
	for i, l := range lines {
		out.WriteString(l)
		out.WriteString(seps[i])
	}
	if Len(out.String()) > MaxBody {
		return "", ErrTooLarge
	}
	return out.String(), nil
}

func listItemsStartingAt(body string, line int) int {
	source := []byte(newlines.Replace(body))
	doc := goldmark.DefaultParser().Parse(text.NewReader(source))
	count := 0
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if _, ok := n.(*ast.ListItem); ok && entering && itemLine(n, source) == line {
			count++
		}
		return ast.WalkContinue, nil
	})
	return count
}

func itemLine(item ast.Node, source []byte) int {
	for c := item.FirstChild(); c != nil; c = c.FirstChild() {
		if lines := c.Lines(); lines.Len() > 0 {
			start := lines.At(0).Start
			n := 1 + strings.Count(string(source[:start]), "\n")
			if _, fenced := c.(*ast.FencedCodeBlock); fenced {
				n--
			}
			return n
		}
	}
	return 0
}
