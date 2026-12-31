package templates

import (
	"strings"
	"testing"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestAgentSessionTemplate(t *testing.T) {
	for _, template := range BuiltinTemplates() {
		if template.ID != "note:template:agent-session" {
			continue
		}
		body, instructions := template.SplitAgentInstructions()
		require.NotEmpty(t, instructions)
		draft := template.Draft(domain.TemplateOptions{})
		require.Equal(t, body, draft.Body)
		require.NotContains(t, draft.Body, instructions)
		require.Equal(t, []string{"session"}, draft.Tags)
		last := -1
		for _, heading := range []string{"Where it stands", "Done", "Decisions", "Verified", "Left to do", "To resume"} {
			next := strings.Index(draft.Body, "## "+heading)
			require.Greater(t, next, last)
			last = next
		}
		return
	}
	t.Fatal("agent session template not found")
}
