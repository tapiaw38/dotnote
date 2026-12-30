package cli

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSplitEditor(t *testing.T) {
	cases := map[string]struct {
		input   string
		want    []string
		failure bool
	}{
		"arguments":        {input: "code --wait", want: []string{"code", "--wait"}},
		"quoted path":      {input: `"/path with spaces/editor" --wait`, want: []string{"/path with spaces/editor", "--wait"}},
		"escaped spaces":   {input: `editor a\ b`, want: []string{"editor", "a b"}},
		"unfinished quote": {input: `editor 'unfinished`, failure: true},
		"missing editor":   {input: "  ", failure: true},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			result, err := splitEditor(test.input)
			if test.failure {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.want, result)
		})
	}
}
