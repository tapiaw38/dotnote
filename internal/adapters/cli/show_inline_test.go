package cli

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestShowKeepsInlineContent(t *testing.T) {
	cases := map[string]struct{ body, want string }{
		"web autolink":               {"See <https://foo.dev/a_b?x=1&y=2> now", "See https://foo.dev/a_b?x=1&y=2 now\n"},
		"mail autolink":              {"Write to <me@example.com>.", "Write to me@example.com.\n"},
		"escaped code":               {"Run `\\.` and `a\\_b`", "Run \\. and a\\_b\n"},
		"entity in code":             {"`&amp;` and &amp;", "&amp; and &\n"},
		"code in a table":            {"| a |\n|---|\n| `x\\_y` |", "┌──────┐\n│ a    │\n├──────┤\n│ x\\_y │\n└──────┘\n"},
		"footnote":                   {"Fact[^a].\n\n[^a]: Source text", "Fact[1].\n\n[1] Source text\n"},
		"alert":                      {"> [!WARNING]\n> Stop here", "> Warning\n> Stop here\n"},
		"plain quote":                {"> Stop here", "> Stop here\n"},
		"hard break with spaces":     {"one  \ntwo", "one\ntwo\n"},
		"hard break with backslash":  {"one\\\ntwo", "one\ntwo\n"},
		"soft break":                 {"one\ntwo", "one two\n"},
		"hard break in a list":       {"- one  \n  two", "- one\n  two\n"},
		"hard break inside emphasis": {"*one  \ntwo*", "one\ntwo\n"},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, test.want, renderShow("", "", test.body, 80, showStyle{}, ""))
		})
	}
}

func TestShowWrapsEachSideOfAHardBreak(t *testing.T) {
	output := renderShow("", "", "alpha beta gamma  \ndelta", 11, showStyle{}, "")
	require.Equal(t, "alpha beta\ngamma\ndelta\n", output)
}

func TestShowStripsControlsFromRawInlineContent(t *testing.T) {
	body := "`a\x1b[31mb\x1fc` <https://foo.dev/\u009b31m> x\x1fy"
	output := renderShow("a\x1fb", "", body, 80, showStyle{}, "")
	require.False(t, strings.ContainsAny(output, "\x1b\x1f\u009b"))
	require.Contains(t, output, "xy")
}
