package markdown

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRenderCodeAttributes(t *testing.T) {
	tests := map[string]struct{ info, want string }{
		"when there are none":           {info: "go", want: `<pre><code class="language-go">`},
		"when all are given":            {info: `ts filename="src/a b.ts" line=70 title="what it does"`, want: `<pre data-filename="src/a b.ts" data-line="70" data-title="what it does"><code class="language-ts">`},
		"when they are not quoted":      {info: "go filename=main.go", want: `<pre data-filename="main.go"><code class="language-go">`},
		"when they contain HTML":        {info: `go filename="<b>&.go"`, want: `<pre data-filename="&lt;b&gt;&amp;.go"><code class="language-go">`},
		"when quotes are escaped":       {info: `go filename="a\"b.go" title="say \"hi\""`, want: `<pre data-filename="a&quot;b.go" data-title="say &quot;hi&quot;"><code class="language-go">`},
		"when it is a Windows path":     {info: `go filename="C:\src\a.go" line=3`, want: `<pre data-filename="C:\src\a.go" data-line="3"><code class="language-go">`},
		"when the line is not valid":    {info: "go line=0 title=x", want: `<pre data-title="x"><code class="language-go">`},
		"when the attribute is unknown": {info: `go onclick="x" data-line="9"`, want: `<pre><code class="language-go">`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want+"a &lt; b\n</code></pre>\n", New().Render("```"+tc.info+"\na < b\n```\n"))
		})
	}
}

func TestRenderAlerts(t *testing.T) {
	alert := func(kind, title, body string) string {
		return `<div class="md-alert md-alert-` + kind + `" role="note">` + "\n" + `<p class="md-alert-title">` + title + "</p>\n" + body + "</div>\n"
	}
	tests := map[string]struct{ source, want string }{
		"when it is a note":                {source: "> [!NOTE]\n> text", want: alert("note", "Note", "<p>text</p>\n")},
		"when it is a tip":                 {source: "> [!TIP]\n> text", want: alert("tip", "Tip", "<p>text</p>\n")},
		"when it is important":             {source: "> [!IMPORTANT]\n> text", want: alert("important", "Important", "<p>text</p>\n")},
		"when it is a lowercase warning":   {source: "> [!warning]  \n> *text*", want: alert("warning", "Warning", "<p><em>text</em></p>\n")},
		"when it has several blocks":       {source: "> [!CAUTION]\n>\n> one\n>\n> two", want: alert("caution", "Caution", "<p>one</p>\n<p>two</p>\n")},
		"when it only has the marker":      {source: "> [!NOTE]", want: alert("note", "Note", "")},
		"when text follows the marker":     {source: "> [!NOTE] text", want: "<blockquote>\n<p>[!NOTE] text</p>\n</blockquote>\n"},
		"when the type is unknown":         {source: "> [!OTHER]\n> text", want: "<blockquote>\n<p>[!OTHER]\ntext</p>\n</blockquote>\n"},
		"when it is an ordinary quotation": {source: "> text", want: "<blockquote>\n<p>text</p>\n</blockquote>\n"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, New().Render(tc.source))
		})
	}
}

func TestRenderFootnotes(t *testing.T) {
	got := New().Render("Claim[^why] and [^missing].\n\n[^why]: Because *yes*.\n")

	assert.Contains(t, got, `<sup id="dn-fnref:1"><a href="#dn-fn:1" class="footnote-ref" role="doc-noteref">1</a></sup>`)
	assert.Contains(t, got, `<li id="dn-fn:1">`)
	assert.Contains(t, got, `href="#dn-fnref:1" class="footnote-backref"`)
	assert.Contains(t, got, "Because <em>yes</em>.")
	assert.Contains(t, got, "[^missing]")
	assert.Equal(t, 1, strings.Count(got, `class="footnotes"`))
}
