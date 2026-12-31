package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const goldenDir = "../../../../testdata/golden/agent"

func load(t *testing.T, name string, into any) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(goldenDir, name))
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, into))
}

type digest struct {
	Length int    `json:"length"`
	Head   string `json:"head"`
	Tail   string `json:"tail"`
}

func (d digest) matches(s string) bool {
	u := utf16.Encode([]rune(s))
	return len(u) == d.Length && strings.HasPrefix(s, d.Head) && strings.HasSuffix(s, d.Tail)
}

func TestExactPatchGolden(t *testing.T) {
	var golden struct {
		MaxBody int `json:"maxBody"`
		Cases   []struct {
			Name       string          `json:"name"`
			Body       *string         `json:"body"`
			BodyRepeat *digest         `json:"bodyRepeat"`
			Edits      json.RawMessage `json:"edits"`
			Result     json.RawMessage `json:"result"`
			Error      string          `json:"error"`
		} `json:"cases"`
	}
	load(t, "exactPatch.json", &golden)
	require.Equal(t, MaxBody, golden.MaxBody)
	require.NotEmpty(t, golden.Cases)
	for _, tc := range golden.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			body := ""
			if tc.Body != nil {
				body = *tc.Body
			} else {
				body = strings.Repeat("x", tc.BodyRepeat.Length-1) + "a"
			}
			var raw []map[string]any
			if err := json.Unmarshal(tc.Edits, &raw); err != nil {
				assert.Equal(t, ErrPatchCount.Error(), tc.Error, "non-array edits are rejected by the typed API")
				return
			}
			edits := make([]Edit, 0, len(raw))
			for _, item := range raw {
				oldText, okOld := item["oldText"].(string)
				newText, okNew := item["newText"].(string)
				if repeat, ok := item["oldTextRepeat"].(map[string]any); ok {
					oldText, okOld = strings.Repeat("a", int(repeat["length"].(float64))), true
				}
				if !okOld || !okNew {
					assert.Equal(t, ErrReplacement.Error(), tc.Error, "mistyped edits are rejected by the typed API")
					return
				}
				edits = append(edits, Edit{OldText: oldText, NewText: newText})
			}
			got, err := ExactPatch(body, edits)
			if tc.Error != "" {
				require.Error(t, err)
				assert.Equal(t, tc.Error, err.Error())
				return
			}
			require.NoError(t, err)
			var plain string
			if json.Unmarshal(tc.Result, &plain) == nil {
				assert.Equal(t, plain, got)
				return
			}
			var d digest
			require.NoError(t, json.Unmarshal(tc.Result, &d))
			assert.True(t, d.matches(got), "length %d", Len(got))
		})
	}
}

func TestSetTaskCheckedGolden(t *testing.T) {
	var golden struct {
		Cases []struct {
			Name    string `json:"name"`
			Body    string `json:"body"`
			Line    any    `json:"line"`
			Checked any    `json:"checked"`
			Result  string `json:"result"`
			Error   string `json:"error"`
		} `json:"cases"`
	}
	load(t, "setTaskChecked.json", &golden)
	require.GreaterOrEqual(t, len(golden.Cases), 40)
	for _, tc := range golden.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			line, okLine := tc.Line.(float64)
			checked, okChecked := tc.Checked.(bool)
			if !okLine || line != float64(int(line)) || !okChecked {
				assert.Equal(t, ErrTaskArguments.Error(), tc.Error, "mistyped arguments are rejected by the typed API")
				return
			}
			got, err := SetTaskChecked(tc.Body, int(line), checked)
			if tc.Error != "" {
				require.Error(t, err)
				assert.Equal(t, tc.Error, err.Error())
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.Result, got)
		})
	}
}

func TestNoteReferenceGolden(t *testing.T) {
	var golden struct {
		Parse []struct {
			Input  any `json:"input"`
			Result *struct {
				ID     string `json:"id"`
				Anchor string `json:"anchor"`
			} `json:"result"`
		} `json:"parse"`
	}
	load(t, "noteReference.json", &golden)
	require.Len(t, golden.Parse, 20)
	for i, tc := range golden.Parse {
		input, isString := tc.Input.(string)
		if !isString {
			assert.Nil(t, tc.Result, "case %d: non-strings are never references", i)
			continue
		}
		got, ok := ParseNoteReference(input)
		if tc.Result == nil {
			assert.False(t, ok, "case %d: %q", i, input)
			continue
		}
		assert.True(t, ok, "case %d: %q", i, input)
		assert.Equal(t, NoteLink{ID: tc.Result.ID, Anchor: tc.Result.Anchor}, got, "case %d", i)
	}
}

func TestSharedNoteLinksMatchTheAgentParser(t *testing.T) {
	data, err := os.ReadFile("../../../../testdata/note-links.json")
	require.NoError(t, err)
	var cases []struct {
		Input     string `json:"input"`
		Canonical string `json:"canonical"`
	}
	require.NoError(t, json.Unmarshal(data, &cases))
	for _, test := range cases {
		link, ok := ParseNoteLink(test.Input)
		require.Equal(t, test.Canonical != "", ok, test.Input)
		if ok {
			canonical := "dotnote:" + link.ID
			if link.Anchor != "" {
				canonical += "#" + link.Anchor
			}
			require.Equal(t, test.Canonical, canonical)
		}
	}
}

func TestLenCountsUTF16Units(t *testing.T) {
	assert.Equal(t, 1, Len("é"))
	assert.Equal(t, 2, Len("😀"))
	assert.Equal(t, 5, Len("a😀bc"))
}

func TestExactPatchLimitsUseUTF16(t *testing.T) {
	body := strings.Repeat("😀", 49_999) + "a"
	_, err := ExactPatch(body, []Edit{{OldText: "a", NewText: "bb"}})
	require.NoError(t, err)
	_, err = ExactPatch(body, []Edit{{OldText: "a", NewText: "bbb"}})
	assert.ErrorIs(t, err, ErrTooLarge)
}

func TestExactPatchFillsOnlyABlankNote(t *testing.T) {
	fill := []Edit{{OldText: "", NewText: "# Tasks"}}
	for _, body := range []string{"", " \n\n"} {
		got, err := ExactPatch(body, fill)
		require.NoError(t, err)
		require.Equal(t, "# Tasks", got)
	}
	_, err := ExactPatch("written", fill)
	require.ErrorIs(t, err, ErrReplacement)
	_, err = ExactPatch("", []Edit{{}})
	require.ErrorIs(t, err, ErrNoChange)
	_, err = ExactPatch("", append(fill, Edit{OldText: "", NewText: "more"}))
	require.ErrorIs(t, err, ErrReplacement)
}
