package markdown

import (
	"bytes"
	"regexp"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/util"
)

var (
	codeAttribute = regexp.MustCompile(`\s(filename|line|title)=(?:"((?:\\"|[^"])*)"|([^\s"]+))`)
	codeLine      = regexp.MustCompile(`^[1-9][0-9]{0,6}$`)
)

func codeAttributes(info []byte) string {
	values := map[string][]byte{}
	for _, match := range codeAttribute.FindAllSubmatch(info, -1) {
		value := bytes.ReplaceAll(match[2], []byte(`\"`), []byte(`"`))
		if len(value) == 0 {
			value = match[3]
		}
		if len(value) > 0 && (string(match[1]) != "line" || codeLine.Match(value)) {
			values[string(match[1])] = value
		}
	}
	out := ""
	for _, name := range []string{"filename", "line", "title"} {
		if value, ok := values[name]; ok {
			out += ` data-` + name + `="` + attr(value) + `"`
		}
	}
	return out
}

func renderFencedCode(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		_, _ = w.WriteString("</code></pre>\n")
		return ast.WalkContinue, nil
	}
	block := n.(*ast.FencedCodeBlock)
	attributes, class := "", ""
	if block.Info != nil {
		attributes = codeAttributes(block.Info.Segment.Value(source))
	}
	width := ""
	if language := block.Language(source); len(language) > 0 {
		class = ` class="language-` + attr(language) + `"`
		if string(language) == "mermaid" && block.Info != nil {
			width = mermaidWidth(block.Info.Segment.Value(source))
		}
	}
	if width != "" {
		attributes += ` data-width="` + attr([]byte(width)) + `"`
	}
	_, _ = w.WriteString("<pre" + attributes + sourceSpanAttr(block) + "><code" + class + ">")
	for i := range block.Lines().Len() {
		line := block.Lines().At(i)
		escape(w, line.Value(source))
	}
	return ast.WalkContinue, nil
}
