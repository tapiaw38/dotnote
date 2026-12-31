package library_test

import (
	"testing"

	"dotnote/internal/domain"
	"dotnote/internal/usecases/library"

	"github.com/stretchr/testify/require"
)

func TestUndoingBulkOperationsKeepsAgentOrigin(t *testing.T) {
	origin := domain.NoteOrigin{Client: "Codex", Project: "api", Branch: "main", Commit: "abcdef0", At: 42}
	cases := map[string]struct {
		operation library.BulkOperation
		between   func(*domain.Library, *library.BulkUndoOutputData)
	}{
		"tag":    {operation: library.BulkOperation{Kind: "addTag", Tag: "review"}},
		"status": {operation: library.BulkOperation{Kind: "status", Status: "Completed"}},
		"trash":  {operation: library.BulkOperation{Kind: "trash"}},
		"trash and permanent deletion": {
			operation: library.BulkOperation{Kind: "trash"},
			between: func(lib *domain.Library, _ *library.BulkUndoOutputData) {
				lib.Notes = lib.Notes[1:]
			},
		},
		"request without origin": {
			operation: library.BulkOperation{Kind: "pin"},
			between: func(_ *domain.Library, undo *library.BulkUndoOutputData) {
				undo.Notes[0].Origin = nil
			},
		},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			service, repo := fixture()
			id := repo.Library.Notes[0].ID
			expected := origin
			repo.Library.Notes[0].Origin = &expected
			undo, err := service.BulkUpdate([]string{id}, test.operation)
			require.NoError(t, err)
			if test.between != nil {
				test.between(repo.Library, &undo)
			}
			require.NoError(t, service.BulkRestore(undo))
			restored := repo.Library.NoteByID(id)
			require.NotNil(t, restored)
			require.Equal(t, &origin, restored.Origin)
		})
	}
}
