package notelink_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"dotnote/internal/platform/notelink"
	"github.com/stretchr/testify/require"
)

func TestSharedNoteLinks(t *testing.T) {
	data, err := os.ReadFile("../../../testdata/note-links.json")
	require.NoError(t, err)
	var cases []struct {
		Input     string `json:"input"`
		Canonical string `json:"canonical"`
	}
	require.NoError(t, json.Unmarshal(data, &cases))
	for _, test := range cases {
		t.Run(test.Input, func(t *testing.T) {
			link, ok := notelink.Parse(test.Input)
			require.Equal(t, test.Canonical != "", ok)
			if ok {
				require.Equal(t, test.Canonical, link.String())
			}
		})
	}
	_, ok := notelink.Parse("dotnote:" + strings.Repeat("x", notelink.MaxBytes))
	require.False(t, ok)
}
