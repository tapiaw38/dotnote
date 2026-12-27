package markdown

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMathBlockPreservesFollowingContent(t *testing.T) {
	cases := map[string]struct {
		source  string
		formula string
		parts   []string
	}{
		"single line followed immediately": {"$$x$$\nFollowing paragraph\n", "x", []string{"Following paragraph"}},
		"single line with blank line":      {"$$x$$\n\nFollowing paragraph\n", "x", []string{"Following paragraph"}},
		"multiline followed immediately":   {"$$\nx\n$$\nFollowing paragraph\n", "x", []string{"Following paragraph"}},
		"multiline with blank line":        {"$$\nx\n$$\n\nFollowing paragraph\n", "x", []string{"Following paragraph"}},
		"single line at end":               {"Before\n\n$$x$$", "x", []string{"Before"}},
		"multiline at end":                 {"Before\n\n$$\nx\n$$", "x", []string{"Before"}},
		"single line trailing text":        {"$$x$$ **same line**\nFollowing paragraph\n", "x", []string{"<strong>same line</strong>", "Following paragraph"}},
		"multiline trailing text":          {"$$\nx\n$$ **same line**\nFollowing paragraph\n", "x", []string{"<strong>same line</strong>", "Following paragraph"}},
		"another formula and heading":      {"$$x$$\n$$y$$\n# Heading\n", "x", []string{`data-tex="y"`, "Heading"}},
		"interrupting a paragraph":         {"Before\n$$x$$\nFollowing paragraph\n", "x", []string{"Before", "Following paragraph"}},
		"following line without newline":   {"$$x$$\nFollowing paragraph", "x", []string{"Following paragraph"}},
		"unclosed quote stays inside":      {"> $$\n> x\nOutside\n", "x", []string{"Outside"}},
		"unclosed list stays inside":       {"- $$\n  x\n- Next item\n", "x", []string{"Next item"}},
		"blank lines inside formula":       {"$$\na\n\nb\n$$\nFollowing paragraph\n", "a\n\nb", []string{"Following paragraph"}},
		"nested quote and list":            {"> - $$\n>   x\n>   $$\n>   Following paragraph\n", "x", []string{"Following paragraph"}},
		"single line in list":              {"- Item\n\n  $$x$$\n  Following paragraph\n- Next item\n", "x", []string{"Item", "Following paragraph", "Next item"}},
		"multiline in list":                {"- Item\n\n  $$\n  x\n  $$\n  Following paragraph\n- Next item\n", "x", []string{"Item", "Following paragraph", "Next item"}},
		"single line in quote":             {"> $$x$$\n> Following paragraph\n\nOutside\n", "x", []string{"Following paragraph", "Outside"}},
		"multiline in quote":               {"> $$\n> x\n> $$\n> Following paragraph\n\nOutside\n", "x", []string{"Following paragraph", "Outside"}},
		"closing line with quote text":     {"> $$\n> x\n> $$ after formula\n> Next line\n", "x", []string{"after formula", "Next line"}},
	}
	adapter := New()
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			for _, render := range []func(string) string{adapter.Render, func(source string) string { return adapter.RenderPreview(source, nil) }} {
				got := render(tc.source)
				assert.Contains(t, got, `class="math display" data-tex="`+tc.formula+`"`)
				for _, part := range tc.parts {
					assert.Contains(t, got, part)
				}
			}
		})
	}
}

func TestMathBlockStaysInsideItsContainer(t *testing.T) {
	cases := map[string]struct {
		source, container, after string
	}{
		"quote": {"> $$\n> x\n> $$\n> Inside\n\nOutside\n", "blockquote", "Inside"},
		"list":  {"- Item\n\n  $$\n  x\n  $$\n  Inside\n\nOutside\n", "li", "Inside"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := New().Render(tc.source)
			start, end := strings.Index(got, "<"+tc.container+">"), strings.Index(got, "</"+tc.container+">")
			require.GreaterOrEqual(t, start, 0, got)
			require.Greater(t, end, start, got)
			assert.Contains(t, got[start:end], `class="math display"`)
			assert.Contains(t, got[start:end], tc.after)
			assert.Contains(t, got[end:], "Outside")
		})
	}
}

func TestMathTrailingTextFollowsListTightness(t *testing.T) {
	assert.NotContains(t, New().Render("- $$x$$ tail\n- next\n"), "<p>")
	assert.Contains(t, New().Render("- $$x$$ tail\n\n- next\n"), "<p>tail</p>")
}
