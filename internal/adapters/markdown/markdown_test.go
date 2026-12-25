package markdown

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const goldenDir = "../../../testdata/golden/markdown"

var mediaURL = regexp.MustCompile(`dotnote-media://local/`)

func documents(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(goldenDir, "*.md"))
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(files), 20)
	names := make([]string, len(files))
	for i, f := range files {
		names[i] = strings.TrimSuffix(filepath.Base(f), ".md")
	}
	return names
}

func read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(goldenDir, name))
	require.NoError(t, err)
	return string(b)
}

func TestRenderMatchesGolden(t *testing.T) {
	adapter := New()
	for _, name := range documents(t) {
		t.Run(name, func(t *testing.T) {
			want := mediaURL.ReplaceAllString(read(t, name+".html"), "/media/")
			assert.Equal(t, want, adapter.Render(read(t, name+".md")))
		})
	}
}

func TestOutlineMatchesGolden(t *testing.T) {
	adapter := New()
	for _, name := range documents(t) {
		t.Run(name, func(t *testing.T) {
			var want []Heading
			require.NoError(t, json.Unmarshal([]byte(read(t, name+".outline.json")), &want))
			got := adapter.Outline(read(t, name+".md"))
			assert.Equal(t, append([]Heading{}, want...), got)
		})
	}
}

func TestAttachmentRangesIgnoreCodeAndRewriteOnlyManagedURLs(t *testing.T) {
	id := strings.Repeat("a", 64) + ".png"
	source := "![photo \\[a\\]](dotnote-asset:" + id + ")\n\n`[fake](dotnote-asset:" + id + ")`\n\n```md\n![code](dotnote-asset:" + id + ")\n```\n"
	ranges := AttachmentRanges(source)
	require.Len(t, ranges, 1)
	require.Equal(t, id, ranges[0].ID)
	rewritten, err := RewriteAttachmentURLs(source, func(string) (string, error) { return "../assets/" + id, nil })
	require.NoError(t, err)
	require.Contains(t, rewritten, "![photo \\[a\\]](../assets/"+id+")")
	require.Contains(t, rewritten, "`[fake](dotnote-asset:"+id+")`")
	require.Contains(t, rewritten, "![code](dotnote-asset:"+id+")")
}

func TestRendererInterface(t *testing.T) {
	var _ Renderer = New()
}

func TestRenderPolicy(t *testing.T) {
	adapter := New()
	cases := []struct{ name, src, want string }{
		{"raw html is text", "<b>x</b>", "<p>&lt;b&gt;x&lt;/b&gt;</p>\n"},
		{"javascript link is text", "[a](javascript:alert(1))", "<p>[a](javascript:alert(1))</p>\n"},
		{"remote image is its label", "![remote](https://example.com/a.png)", "<p>remote</p>\n"},
		{"managed raster image", "![a](dotnote-asset:" + strings.Repeat("a", 64) + ".png)", "<p><img src=\"/media/" + strings.Repeat("a", 64) + ".png\" alt=\"a\" loading=\"lazy\"></p>\n"},
		{"punycode host", "[é](http://exämple.com/ü)", "<p><a href=\"http://xn--exmple-cua.com/%C3%BC\">é</a></p>\n"},
		{"crlf normalized", "- [x] a\r\n", "<ul>\n<li><input type=\"checkbox\" class=\"md-task-check\" disabled aria-label=\"Completed task\" checked> <span class=\"md-task-done\">a</span></li>\n</ul>\n"},
		{"empty", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, adapter.Render(tc.src))
		})
	}
}

func TestOutlineDetails(t *testing.T) {
	got := New().Outline("intro\n\n# A\n\n```\n# no\n```\n\nSetext\n===\n\n## A\n")
	assert.Equal(t, []Heading{
		{ID: "a", Text: "A", Line: 3, Level: 1},
		{ID: "setext", Text: "Setext", Line: 9, Level: 1},
		{ID: "a-2", Text: "A", Line: 12, Level: 2},
	}, got)
	assert.Equal(t, []Heading{}, New().Outline("no headings"))
}

func TestImageSizeSpecifiers(t *testing.T) {
	adapter := New()
	id := strings.Repeat("a", 64) + ".png"
	got := adapter.Render("![w:320 h:240](dotnote-asset:" + id + ")")
	want := `<p><img src="/media/` + id + `" alt="" loading="lazy" width="320" height="240"></p>` + "\n"
	assert.Equal(t, want, got)
	got = adapter.Render("![caption w:50%](dotnote-asset:" + id + ")")
	assert.Contains(t, got, `alt="caption"`)
	assert.Contains(t, got, `style="width:50%"`)
}

func TestMathExtensionAndCodeIsolation(t *testing.T) {
	adapter := New()
	inline := adapter.Render("Euler $e^{i\\pi}$ works")
	assert.Contains(t, inline, `<span class="math" data-tex="e^{i\pi}">`)
	block := adapter.Render("$$ E = mc^2 $$")
	assert.Contains(t, block, `<div class="math display" data-tex="E = mc^2">`)
	multi := adapter.Render("$$\n\\frac{1}{2}\n$$")
	assert.Contains(t, multi, `<div class="math display" data-tex="\frac{1}{2}">`)
	code := adapter.Render("`$PATH` and ```\n$HOME\n```")
	assert.NotContains(t, code, `class="math"`)
	assert.Contains(t, code, "$PATH")
	invalid := adapter.Render("$\\frac{1$")
	assert.Contains(t, invalid, `class="math"`)
	assert.Contains(t, invalid, `\frac{1`)
}
