package markdown

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTaskProgressCorpusMatchesThePreview(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "task-progress.json"))
	require.NoError(t, err)
	var cases []struct {
		Name   string `json:"name"`
		Source string `json:"source"`
		Done   int    `json:"done"`
		Total  int    `json:"total"`
	}
	require.NoError(t, json.Unmarshal(raw, &cases))
	require.NotEmpty(t, cases)
	adapter := New()
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			html := adapter.Render(tc.Source)

			assert.Equal(t, tc.Total, strings.Count(html, `class="md-task-check"`), html)
			assert.Equal(t, tc.Done, strings.Count(html, `aria-label="Completed task"`), html)
		})
	}
}
