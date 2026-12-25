package domain

import "testing"

func TestNoteSplitAgentInstructions(t *testing.T) {
	cases := map[string]struct {
		body         string
		clean        string
		instructions string
	}{
		"no block":        {"# Title\n\nBody", "# Title\n\nBody", ""},
		"one block":       {"<!-- agent -->\nUse dotnote links.\n<!-- /agent -->\n# Title\n\nBody\n", "# Title\n\nBody\n", "Use dotnote links."},
		"unclosed block":  {"# Title\n\n<!-- agent -->\nnot closed", "# Title\n\n<!-- agent -->\nnot closed", ""},
		"multiple blocks": {"<!-- agent -->one<!-- /agent -->\nBody\n<!-- agent -->two<!-- /agent -->", "Body", "one\n\ntwo"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			clean, instructions := (Note{Body: tc.body}).SplitAgentInstructions()
			if clean != tc.clean || instructions != tc.instructions {
				t.Fatalf("got (%q,%q) want (%q,%q)", clean, instructions, tc.clean, tc.instructions)
			}
			tmplClean, tmplInstructions := (Template{Body: tc.body}).SplitAgentInstructions()
			if tmplClean != tc.clean || tmplInstructions != tc.instructions {
				t.Fatalf("template got (%q,%q) want (%q,%q)", tmplClean, tmplInstructions, tc.clean, tc.instructions)
			}
		})
	}
}
