package core

import (
	"testing"

	"github.com/stretchr/testify/require"

	md "dotnote/internal/adapters/markdown"
)

func sections(body string) []Section {
	out := []Section{}
	for _, h := range md.New().Outline(body) {
		out = append(out, Section{ID: h.ID, Line: h.Line, Level: h.Level})
	}
	return out
}

func TestResolveFragmentMatchesPreviewAnchors(t *testing.T) {
	body := "```sh\n# Deploy\n```\n\n## Deploy\nreal\n\n## See [docs](https://x.y) here\nlinked\n\n## run_all\nsnake\n\nSetext\n---\nunder"
	for anchor, want := range map[string]string{
		"deploy":        "## Deploy\nreal",
		"see-docs-here": "## See [docs](https://x.y) here\nlinked",
		"run_all":       "## run_all\nsnake",
		"setext":        "Setext\n---\nunder",
	} {
		f, err := ResolveFragment(body, anchor, sections(body))
		require.NoError(t, err, anchor)
		require.Equal(t, want, f.Text, anchor)
	}
}

func TestResolveFragment(t *testing.T) {
	body := "# Plan\n\nIntro\n\n## Steps\n- one\n- two\n\n## Steps\nSecond\n\n### Detail\nText\n\n## End"
	f, err := ResolveFragment(body, "L6-L7", sections(body))
	require.NoError(t, err)
	require.Equal(t, "lines", f.Kind)
	require.Equal(t, "- one\n- two", f.Text)
	_, err = ResolveFragment(body, "L90", sections(body))
	require.Error(t, err)
	f, err = ResolveFragment(body, "steps", sections(body))
	require.NoError(t, err)
	require.Equal(t, "heading", f.Kind)
	require.Contains(t, f.Text, "## Steps\n- one\n- two")
	require.NotContains(t, f.Text, "Second")
	f, err = ResolveFragment(body, "steps-2", sections(body))
	require.NoError(t, err)
	require.Contains(t, f.Text, "### Detail")
	f, err = ResolveFragment(body, "missing", sections(body))
	require.Error(t, err)
}
