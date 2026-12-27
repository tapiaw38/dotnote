package markdown

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type renderCase struct {
	source   string
	contains []string
	excludes []string
}

func assertRenderCases(t *testing.T, cases map[string]renderCase) {
	t.Helper()
	adapter := New()
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := adapter.Render(tc.source)
			for _, want := range tc.contains {
				assert.Contains(t, got, want)
			}
			for _, unwanted := range tc.excludes {
				assert.NotContains(t, got, unwanted)
			}
		})
	}
}

func TestHiddenComments(t *testing.T) {
	assertRenderCases(t, map[string]renderCase{
		"inline":                  {source: "a <!-- secret --> b", contains: []string{"<p>a  b</p>"}, excludes: []string{"secret"}},
		"inline across lines":     {source: "a <!-- one\ntwo --> b", contains: []string{"<p>a  b</p>"}, excludes: []string{"one", "two"}},
		"block across blank":      {source: "first\n\n<!--\nsecret\n\n# hidden\n-->\n\nlast", contains: []string{"<p>first</p>\n<p>last</p>\n"}, excludes: []string{"secret", "hidden"}},
		"interrupts paragraph":    {source: "first\n<!-- secret -->\nlast", contains: []string{"<p>first</p>\n<p>last</p>\n"}, excludes: []string{"secret"}},
		"text after closer":       {source: "<!--\n\nsecret\n--> **tail**", contains: []string{"<p><strong>tail</strong></p>"}, excludes: []string{"secret"}},
		"two on one line":         {source: "<!-- a --> mid <!-- b -->", contains: []string{"<p>mid </p>"}, excludes: []string{"&lt;!--"}},
		"empty forms":             {source: "a<!-->b<!--->c", contains: []string{"<p>abc</p>"}},
		"unclosed":                {source: "<!-- pendiente\n\n# Title\n\n**bold**", contains: []string{"&lt;!-- pendiente", "Title</h1>", "<strong>bold</strong>"}},
		"unclosed inline":         {source: "a <!-- pendiente\nb", contains: []string{"a &lt;!-- pendiente", "b</p>"}},
		"closer outside quote":    {source: "> <!--\n> a\n\nb -->", contains: []string{"<blockquote>\n<p>&lt;!", "b --&gt;"}},
		"closer inside quote":     {source: "> <!--\n>\n> secret\n> -->\n> shown", contains: []string{"<blockquote>\n<p>shown</p>\n</blockquote>"}, excludes: []string{"secret"}},
		"closer outside list":     {source: "- <!--\n\nb -->", contains: []string{"<li>&lt;!", "b --&gt;"}},
		"closer inside list":      {source: "- <!--\n\n  secret\n  -->", excludes: []string{"secret", "&lt;!--"}},
		"inline code":             {source: "`<!-- shown -->`", contains: []string{"<code>&lt;!-- shown --&gt;</code>"}},
		"fenced code":             {source: "```\n<!-- shown -->\n```", contains: []string{"&lt;!-- shown --&gt;"}},
		"indented code":           {source: "    <!-- shown -->", contains: []string{"<pre><code>&lt;!-- shown --&gt;"}},
		"script inside comment":   {source: "<!-- <script>alert(1)</script> -->", excludes: []string{"script", "alert"}},
		"script after comment":    {source: "<!-- a --><script>alert(1)</script>", contains: []string{"&lt;script&gt;"}, excludes: []string{"<script"}},
		"many unclosed are cheap": {source: strings.Repeat("<!-- x\n\n", 3000) + strings.Repeat("a <!-- ", 3000), contains: []string{"&lt;!--"}},
	})
}

func TestAllowedTags(t *testing.T) {
	assertRenderCases(t, map[string]renderCase{
		"subscript":                 {source: "H<sub>2</sub>O", contains: []string{"<p>H<sub>2</sub>O</p>"}},
		"superscript":               {source: "x<sup>2</sup>", contains: []string{"<p>x<sup>2</sup></p>"}},
		"mark with emphasis":        {source: "<mark>**clave** y *más*</mark>", contains: []string{"<p><mark><strong>clave</strong> y <em>más</em></mark></p>"}},
		"nested":                    {source: "<mark>a<sub>1</sub></mark>", contains: []string{"<mark>a<sub>1</sub></mark>"}},
		"across soft break":         {source: "<mark>a\nb</mark>\nc", contains: []string{"<p><mark>a\nb</mark>\nc</p>"}},
		"in heading":                {source: "# <mark>Plan</mark>", contains: []string{`id="dn-heading-plan"`, "<mark>Plan</mark></h1>"}},
		"in table":                  {source: "| a |\n|---|\n| <mark>b</mark> |", contains: []string{"<td><mark>b</mark></td>"}},
		"attributes":                {source: `<mark onclick="x()">clave</mark>`, contains: []string{"&lt;mark onclick=", "clave&lt;/mark&gt;"}, excludes: []string{"<mark"}},
		"style attribute":           {source: `<sub style="x">a</sub>`, contains: []string{"&lt;sub style="}, excludes: []string{"<sub"}},
		"unclosed":                  {source: "<mark>clave **b**", contains: []string{"&lt;mark&gt;clave <strong>b</strong>"}, excludes: []string{"<mark"}},
		"stray closer":              {source: "a</sup>", contains: []string{"a&lt;/sup&gt;"}, excludes: []string{"</sup>"}},
		"crossed":                   {source: "<mark><sub>a</mark></sub>", contains: []string{"<mark>&lt;sub&gt;a</mark>&lt;/sub&gt;"}},
		"crossing emphasis":         {source: "<mark>a *b</mark> c*", contains: []string{"&lt;mark&gt;", "&lt;/mark&gt;"}, excludes: []string{"<mark"}},
		"across blocks":             {source: "<mark>a\n\nb</mark>", excludes: []string{"<mark", "</mark>"}},
		"uppercase":                 {source: "<MARK>a</MARK>", contains: []string{"&lt;MARK&gt;"}, excludes: []string{"<mark", "<MARK"}},
		"in code":                   {source: "`<mark>a</mark>`", contains: []string{"<code>&lt;mark&gt;a&lt;/mark&gt;</code>"}},
		"other tags stay text":      {source: "<b>x</b><script>y</script>", contains: []string{"&lt;b&gt;", "&lt;script&gt;"}, excludes: []string{"<b>", "<script"}},
		"single tilde stays strike": {source: "~x~", contains: []string{"<s>x</s>"}, excludes: []string{"<sub"}},
	})
}

func TestBareLinks(t *testing.T) {
	assertRenderCases(t, map[string]renderCase{
		"end of sentence":     {source: "Ver https://example.com/a.", contains: []string{`Ver <a href="https://example.com/a">https://example.com/a</a>.</p>`}},
		"line start":          {source: "http://example.com", contains: []string{`<a href="http://example.com">http://example.com</a>`}},
		"parentheses":         {source: "(see https://example.com/a_(b))", contains: []string{`href="https://example.com/a_(b)"`, "</a>)</p>"}},
		"query":               {source: "https://example.com/?q=1&a=2", contains: []string{`href="https://example.com/?q=1&amp;a=2"`, ">https://example.com/?q=1&amp;a=2</a>"}},
		"label is literal":    {source: "https://example.com/a--b...(c)", contains: []string{">https://example.com/a--b...(c)</a>"}},
		"punycode":            {source: "http://exämple.com/ü", contains: []string{`href="http://xn--exmple-cua.com/%C3%BC"`, ">http://exämple.com/ü</a>"}},
		"ip and port":         {source: "http://127.0.0.1:8080/x", contains: []string{`href="http://127.0.0.1:8080/x"`}},
		"localhost":           {source: "http://localhost:3000", contains: []string{`href="http://localhost:3000"`}},
		"quoted":              {source: `say "https://example.com" now https://example.com/x"y`, contains: []string{`<a href="https://example.com/x">`}, excludes: []string{`href="https://example.com/x%22`}},
		"inline code":         {source: "`https://example.com`", excludes: []string{"<a "}},
		"fenced code":         {source: "```\nhttps://example.com\n```", excludes: []string{"<a "}},
		"inside link label":   {source: "[x https://a.example](https://b.example)", contains: []string{`<a href="https://b.example">x https://a.example</a>`}},
		"other schemes":       {source: "ftp://example.com javascript://x.com/%0aalert(1) file:///etc/passwd", excludes: []string{"<a "}},
		"www and email":       {source: "www.example.com me@example.com", excludes: []string{"<a "}},
		"html in url":         {source: `https://example.com/"><img src=x>`, excludes: []string{"<img"}},
		"inside allowed tags": {source: "<mark> https://example.com</mark>", contains: []string{`<mark> <a href="https://example.com">https://example.com</a></mark>`}},
	})
}

func TestExtensionsWithAlertsAndFootnotes(t *testing.T) {
	assertRenderCases(t, map[string]renderCase{
		"comment inside alert":         {source: "> [!NOTE]\n> <!-- secret -->\n> shown", contains: []string{"md-alert-note", "<p>shown</p>"}, excludes: []string{"secret"}},
		"inline comment inside alert":  {source: "> [!TIP]\n> a <!-- secret --> b", contains: []string{"md-alert-tip", "<p>a  b</p>"}, excludes: []string{"secret"}},
		"multiline comment in alert":   {source: "> [!WARNING]\n> <!--\n>\n> secret\n> -->\n> shown", contains: []string{"md-alert-warning", "shown"}, excludes: []string{"secret"}},
		"comment inside footnote":      {source: "a[^1]\n\n[^1]: note <!-- secret --> end\n\n    <!--\n\n    hidden\n    -->", contains: []string{`id="dn-fn:1"`, "note  end"}, excludes: []string{"secret", "hidden"}},
		"comment inside list":          {source: "- one <!-- secret -->\n- <!--\n  hidden\n  -->\n- three", contains: []string{"<li>one </li>", "<li>three</li>"}, excludes: []string{"secret", "hidden"}},
		"footnote only in a comment":   {source: "a <!-- [^1] -->\n\n[^1]: n", excludes: []string{"footnote"}},
		"bare link in footnote":        {source: "a[^1]\n\n[^1]: https://example.com/x.", contains: []string{`<a href="https://example.com/x">https://example.com/x</a>.`}},
		"bare link in alert":           {source: "> [!NOTE]\n> https://example.com", contains: []string{`<a href="https://example.com">`}},
		"tags in alert and footnote":   {source: "> [!NOTE]\n> <mark>a</mark>[^1]\n\n[^1]: H<sub>2</sub>O", contains: []string{"<mark>a</mark>", "H<sub>2</sub>O"}},
		"footnote inside mark":         {source: "<mark>a[^1]</mark>\n\n[^1]: n", contains: []string{`<mark>a<sup id="dn-fnref:1">`}},
		"comment in fence attributes":  {source: "```go title=\"<!-- x -->\"\n<!-- kept -->\n```", contains: []string{"&lt;!-- kept --&gt;", `data-title="&lt;!-- x --&gt;"`}},
		"comment in alert fence":       {source: "> [!NOTE]\n> ```\n> <!-- kept -->\n> ```", contains: []string{"&lt;!-- kept --&gt;"}},
		"comment in footnote code":     {source: "a[^1]\n\n[^1]: `<!-- kept -->`", contains: []string{"<code>&lt;!-- kept --&gt;</code>"}},
		"template instruction markers": {source: "<!-- agent -->\nDo this\n<!-- /agent -->", contains: []string{"<p>Do this</p>"}, excludes: []string{"agent"}},
	})
}

func TestExtensionsKeepHeadingAnchors(t *testing.T) {
	adapter := New()
	plain := adapter.Outline("## Plan B\n\n## See https://example.com/a")
	decorated := adapter.Outline("## <mark>Plan</mark> <sup>B</sup> <!-- hidden -->\n\n## See https://example.com/a")
	require.Len(t, decorated, 2)
	for i, heading := range plain {
		assert.Equal(t, heading.ID, decorated[i].ID)
		assert.Equal(t, heading.Text, decorated[i].Text)
	}
}

func TestNestedFootnoteDefinitionsDoNotPanic(t *testing.T) {
	adapter := New()
	for name, source := range map[string]string{
		"heading in a nested definition": "a[^1]\n\n[^1]:[^1]:\t# h",
		"nested in a list":               "x[^1]\n\n[^1]:[^1]:\t#\n\n- ~|[(---[^1]:\n> http://a.b",
		"nested in a quote":              "a[^1]\n\n[^1]: > [^2]:\t# h",
		"nested below":                   "a[^1]\n\n[^1]: text\n\n    [^2]: # h\n",
	} {
		t.Run(name, func(t *testing.T) {
			assert.NotPanics(t, func() {
				assert.Contains(t, adapter.Render(source), `id="dn-fn:1"`)
				adapter.Outline(source)
			})
		})
	}
}
