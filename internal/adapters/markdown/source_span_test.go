package markdown

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/stretchr/testify/require"
)

var spanAttr = regexp.MustCompile(`data-md-start="(\d+)" data-md-end="(\d+)"`)

func previewImages(string) (string, bool) { return "/img", true }

func utf16Slice(source string, start, end int) string {
	units := utf16.Encode([]rune(source))
	if start < 0 || end < start || end > len(units) {
		return ""
	}
	return string(utf16.Decode(units[start:end]))
}

func spanSlices(t *testing.T, source, html string) []string {
	t.Helper()
	matches := spanAttr.FindAllStringSubmatch(html, -1)
	out := make([]string, 0, len(matches))
	for _, match := range matches {
		start, err := strconv.Atoi(match[1])
		require.NoError(t, err)
		end, err := strconv.Atoi(match[2])
		require.NoError(t, err)
		out = append(out, utf16Slice(source, start, end))
	}
	return out
}

func TestPreviewMarksInlineImagesAndMermaidOpenings(t *testing.T) {
	adapter := New()
	cases := map[string]struct {
		source string
		want   []string
	}{
		"accents and emoji": {"á😀 ![a](x.png)", []string{"![a](x.png)"}},
		"crlf":              {"antes\r\n![a](x.png)\r\n", []string{"![a](x.png)"}},
		"two images":        {"![a](x.png) ![a](x.png)", []string{"![a](x.png)", "![a](x.png)"}},
		"list":              {"- ![a](x.png)", []string{"![a](x.png)"}},
		"quote":             {"> ![a](x.png)", []string{"![a](x.png)"}},
		"table":             {"| h |\n| --- |\n| ![a](x.png) |", []string{"![a](x.png)"}},
		"link":              {"[![a](x.png)](https://example.com)", []string{"![a](x.png)"}},
		"empty alt":         {"![](x.png)", []string{"![](x.png)"}},
		"parentheses":       {"![a](foo(bar).png)", []string{"![a](foo(bar).png)"}},
		"title":             {"![a](x.png \"t\")", []string{"![a](x.png \"t\")"}},
		"indent":            {"  ![a](x.png)", []string{"![a](x.png)"}},
		"angle":             {"![a](<x y.png>)", []string{"![a](<x y.png>)"}},
		"nul before image":  {"a\x00![a](x.png)", []string{"![a](x.png)"}},
		"mermaid":           {"```mermaid w:480\ngraph LR\n```\n", []string{"```mermaid w:480"}},
		"tilde fence":       {"~~~mermaid w:50%\ngraph LR\n~~~\n", []string{"~~~mermaid w:50%"}},
		"indented fence":    {"  ```mermaid w:240\ngraph LR\n  ```\n", []string{"```mermaid w:240"}},
		"quoted fence":      {"> ```mermaid\n> graph LR\n> ```\n", []string{"```mermaid"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			html := adapter.RenderPreview(tc.source, previewImages)
			require.Equal(t, tc.want, spanSlices(t, tc.source, html))
			require.NotContains(t, adapter.Render(tc.source), "data-md-")
		})
	}
}

func TestPreviewOmitsUnsafeOrNonInlineSpans(t *testing.T) {
	adapter := New()
	for _, source := range []string{
		"`![a](x.png)`",
		"```\n![a](x.png)\n```\n",
		"![a][r]\n\n[r]: x.png\n",
		"<span data-md-start=\"0\" data-md-end=\"4\">x</span>",
	} {
		html := adapter.RenderPreview(source, previewImages)
		require.NotContains(t, html, `data-md-start="`)
		require.NotContains(t, html, "<span data-md-start")
	}
	forged := adapter.RenderPreview("<b data-md-start=\"1\" data-md-end=\"2\">x</b>", previewImages)
	require.Contains(t, forged, "&lt;b data-md-start=")
	require.NotContains(t, forged, `<b data-md-start`)
}

func TestMermaidWidthOnPreviewAndExport(t *testing.T) {
	adapter := New()
	cases := map[string]struct {
		source string
		width  string
	}{
		"pixels":      {"```mermaid w:480\ngraph LR\n```\n", "480"},
		"percent":     {"```mermaid w:50%\ngraph LR\n```\n", "50%"},
		"full":        {"```mermaid w:100%\ngraph LR\n```\n", "100%"},
		"zero":        {"```mermaid w:0\ngraph LR\n```\n", ""},
		"too wide":    {"```mermaid w:101%\ngraph LR\n```\n", ""},
		"plain":       {"```mermaid\ngraph LR\n```\n", ""},
		"other fence": {"```go w:240\npackage main\n```\n", ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			preview := adapter.RenderPreview(tc.source, nil)
			exported := adapter.Render(tc.source)
			if tc.width == "" {
				require.NotContains(t, preview, "data-width=")
				require.NotContains(t, exported, "data-width=")
				return
			}
			require.Contains(t, preview, `data-width="`+tc.width+`"`)
			require.Contains(t, exported, `data-width="`+tc.width+`"`)
			require.NotContains(t, exported, "data-md-")
		})
	}
}

func TestPreviewRemoteCardKeepsSourceSpan(t *testing.T) {
	source := "![remote](https://example.com/a.png)"
	html := New().RenderPreview(source, previewImages)
	require.Contains(t, html, `class="md-remote-image"`)
	require.Equal(t, []string{source}, spanSlices(t, source, html))
	require.False(t, strings.Contains(New().Render(source), "data-md-"))
}
