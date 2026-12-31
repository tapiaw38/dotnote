package cli

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestShowMermaidFlowchartAndFallback(t *testing.T) {
	body := "```mermaid\nflowchart LR\n A[Agente] -->|escribe| B(Dotnote)\n B --> C{¿Tiene origen?}\n```\n"
	link := "dotnote:bbb2b78d-16c0-4c02-b8c2-07a1131c1dc1"
	diagram := renderShow("", "", body, 60, showStyle{}, link)
	require.Contains(t, diagram, "Mermaid · flowchart")
	require.Contains(t, diagram, "│ Agente │ ── escribe ──▶ │ Dotnote │")
	require.Contains(t, diagram, "│ Dotnote │ ──▶ │ ¿Tiene origen? │")
	require.NotContains(t, diagram, "A[Agente]")
	for _, line := range strings.Split(diagram, "\n") {
		require.LessOrEqual(t, displayWidth(line), 60)
	}
	narrow := renderShow("", "", body, 20, showStyle{}, link)
	require.NotContains(t, narrow, "┌")
	require.Contains(t, narrow, "│ flowchart LR")
	require.Contains(t, narrow, "Open in Dotnote: "+link)
	sequence := renderShow("", "", "```mermaid\nsequenceDiagram\n    A->>B: Hello\n```\n", 60, showStyle{}, link)
	require.Contains(t, sequence, "Mermaid · sequenceDiagram")
	require.Contains(t, sequence, "│     A->>B: Hello")
}
