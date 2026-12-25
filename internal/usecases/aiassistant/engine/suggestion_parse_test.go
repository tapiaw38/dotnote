package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseInsertToleratesWrappedJSON(t *testing.T) {
	tests := map[string]struct {
		text   string
		want   string
		wantOK bool
	}{
		"plain object":      {text: `{"insert":" next words"}`, want: " next words", wantOK: true},
		"fenced object":     {text: "```json\n{\"insert\":\" next\"}\n```", want: " next", wantOK: true},
		"surrounding prose": {text: `Sure: {"insert":"uled today"} done`, want: "uled today", wantOK: true},
		"empty insert":      {text: `{"insert":""}`, want: "", wantOK: true},
		"no object":         {text: "just text", wantOK: false},
		"extra keys":        {text: `{"insert":"a","why":"b"}`, wantOK: false},
		"non string insert": {text: `{"insert":3}`, wantOK: false},
		"broken object":     {text: `{"insert":"a"`, wantOK: false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, ok := parseInsert(tc.text)

			assert.Equal(t, tc.wantOK, ok)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestRepeatsFollowingText(t *testing.T) {
	tests := map[string]struct {
		insert string
		after  string
		want   bool
	}{
		"repeats suffix":   {insert: " the report", after: " the report is ready", want: true},
		"new text":         {insert: " the report", after: " tomorrow", want: false},
		"nothing after":    {insert: " the report", after: "", want: false},
		"whitespace after": {insert: " the report", after: "   ", want: false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, repeatsFollowingText(tc.insert, tc.after))
		})
	}
}
