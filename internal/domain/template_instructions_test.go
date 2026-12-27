package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTemplateInstructionsAreSeparated(t *testing.T) {
	cases := map[string]struct {
		template     Template
		body         string
		instructions string
	}{
		"explicit only": {Template{Body: "Body", AgentInstructions: "  Explicit  "}, "Body", "Explicit"},
		"embedded only": {Template{Body: "Body\n<!-- agent -->Embedded<!-- /agent -->"}, "Body", "Embedded"},
		"both":          {Template{Body: "Body\n<!-- agent -->Embedded<!-- /agent -->", AgentInstructions: "Explicit"}, "Body", "Explicit\n\nEmbedded"},
		"duplicate":     {Template{Body: "Body\n<!-- agent -->Same<!-- /agent -->", AgentInstructions: "Same"}, "Body", "Same"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			body, instructions := tc.template.SplitAgentInstructions()
			assert.Equal(t, tc.body, body)
			assert.Equal(t, tc.instructions, instructions)
		})
	}
}
