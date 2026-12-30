package library

import (
	"encoding/json"
	"testing"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestNoteOutputSerializesAgentOriginWithWireFields(t *testing.T) {
	note := domain.Note{ID: "n", Title: "T", Body: "B", Origin: &domain.NoteOrigin{Client: "Codex", Project: "api", Branch: "main", Commit: "abcdef0", At: 42}}
	data, err := json.Marshal(toNoteOutputData(note))
	require.NoError(t, err)
	require.Contains(t, string(data), `"origin":{"client":"Codex","project":"api","branch":"main","commit":"abcdef0","at":42}`)
}
