package cli

import (
	"os"
	"strings"
	"testing"

	"github.com/rivo/uniseg"
	"github.com/stretchr/testify/require"
)

func TestRenderShowElementsAndSafety(t *testing.T) {
	body := "## Heading\n\n- [x] done\n- [ ] todo\n\n| Column | Wide |\n|---|---|\n| one | 漢字 |\n\n![diagram](image.png)\n\n```mermaid\ngraph TD; A-->B\n```\n\nInline $x^2$\n\n$$\ny^2\n$$\n\nunsafe \x1b]52;c;YQ==\a \u009b31m\n"
	output := renderShow("Title", "Work · Active · now", body, 80, showStyle{}, "")
	for _, text := range []string{"Title", "Work · Active · now", "Heading", "✓ done", "☐ todo", "Column", "Wide", "漢字", "diagram", "image.png", "Mermaid", "graph TD; A-->B", "$x^2$", "y^2", "┌", "│", "┘"} {
		require.Contains(t, output, text)
	}
	require.NotContains(t, output, "# Heading")
	require.NotContains(t, output, "\x1b")
	require.NotContains(t, output, "\a")
	require.NotContains(t, output, "\u009b")
}

func TestShowFiltersResolvedEntitiesBeforeStyling(t *testing.T) {
	body := "a &#27;[31mrojo &#x1b;]52;c;QQ==&#7; &#155;31m\n\n| &#27;[31mtable | x |\n|---|---|\n| &#x1b;]52;c;QQ==&#7; | &#155; |\n\n`&#27;[31mcode`\n\n![&#27;[31mimage](x&#27;[31m.png)\n\n[&#27;[31mlink](https://example.invalid/&#27;[31m)\n\n**bold** *italic*"
	for _, enabled := range []bool{false, true} {
		output := renderShow("&#27;[31mtitle", "&#155; notebook · Active · now", body, 80, showStyle{enabled: enabled}, "")
		require.NotContains(t, output, "\x1b[31m")
		require.NotContains(t, output, "\x1b]52")
		require.NotContains(t, output, "\a")
		require.NotContains(t, output, "\u009b")
		if enabled {
			require.Contains(t, output, "\x1b[1m")
			require.Contains(t, output, "\x1b[3m")
			require.Contains(t, output, "\x1b[4m")
		} else {
			require.NotContains(t, output, "\x1b")
		}
	}
}

func TestTerminalStyleRespectsEnvironment(t *testing.T) {
	t.Setenv("TERM", "xterm")
	t.Setenv("NO_COLOR", "temporary")
	require.NoError(t, os.Unsetenv("NO_COLOR"))
	require.True(t, terminalStyle(true).enabled)
	t.Setenv("NO_COLOR", "1")
	require.False(t, terminalStyle(true).enabled)
	require.NoError(t, os.Unsetenv("NO_COLOR"))
	t.Setenv("TERM", "dumb")
	require.False(t, terminalStyle(true).enabled)
	require.False(t, terminalStyle(false).enabled)
}

func TestWrapTextUsesGraphemeWidth(t *testing.T) {
	output := wrapText("漢字漢字漢字漢字", 6)
	for _, line := range strings.Split(output, "\n") {
		require.LessOrEqual(t, uniseg.StringWidth(line), 6)
	}
	require.Equal(t, "漢字漢字漢字漢字", strings.ReplaceAll(output, "\n", ""))
}
