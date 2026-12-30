package cli

import (
	"strings"
	"testing"

	"github.com/rivo/uniseg"
	"github.com/stretchr/testify/require"
)

func TestRenderShowElementsAndSafety(t *testing.T) {
	body := "## Heading\n\n- [x] done\n- [ ] todo\n\n| Column | Wide |\n|---|---|\n| one | 漢字 |\n\n![diagram](image.png)\n\n```mermaid\ngraph TD; A-->B\n```\n\nInline $x^2$\n\n$$\ny^2\n$$\n\nunsafe \x1b]52;c;YQ==\a \u009b31m\n"
	output := renderShow("Title", body, 80)
	for _, text := range []string{"# Title", "## Heading", "[x] done", "[ ] todo", "Column", "Wide", "漢字", "diagram", "image.png", "mermaid", "graph TD; A-->B", "$x^2$", "y^2"} {
		require.Contains(t, output, text)
	}
	require.NotContains(t, output, "\x1b")
	require.NotContains(t, output, "\a")
	require.NotContains(t, output, "\u009b")
}

func TestWrapTextUsesGraphemeWidth(t *testing.T) {
	output := wrapText("漢字漢字漢字漢字", 6)
	for _, line := range strings.Split(output, "\n") {
		require.LessOrEqual(t, uniseg.StringWidth(line), 6)
	}
	require.Equal(t, "漢字漢字漢字漢字", strings.ReplaceAll(output, "\n", ""))
}
