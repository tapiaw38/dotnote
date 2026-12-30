package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNoteCloneDoesNotShareOrigin(t *testing.T) {
	note := Note{Origin: &NoteOrigin{Client: "Codex", Project: "api", Branch: "main", Commit: "abcdef0", At: 10}}
	clone := note.Clone()
	require.Equal(t, note.Origin, clone.Origin)
	require.NotSame(t, note.Origin, clone.Origin)
	clone.Origin.Project = "other"
	require.Equal(t, "api", note.Origin.Project)
}
