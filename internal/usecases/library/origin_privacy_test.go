package library

import (
	"encoding/json"
	"testing"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestNoteOutputOmitsAgentOrigin(t *testing.T) {
	note := domain.Note{ID: "n", Title: "T", Body: "B", Origin: &domain.NoteOrigin{Client: "Codex", Project: "/private/project", Branch: "secret-branch", Commit: "abcdef0", At: 42}}
	data, err := json.Marshal(toNoteOutputData(note))
	require.NoError(t, err)
	require.NotContains(t, string(data), "origin")
	require.NotContains(t, string(data), "/private/project")
	require.NotContains(t, string(data), "secret-branch")
	require.NotContains(t, string(data), "abcdef0")
}
