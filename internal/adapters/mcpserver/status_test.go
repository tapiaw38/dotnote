package mcpserver_test

import (
	"testing"

	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/agent/bridge"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAgentRejectsAnUnknownStatusWithTheSharedCode(t *testing.T) {
	book, noteID := "b0000000-0000-4000-8000-000000000001", "a0000000-0000-4000-8000-000000000001"
	library := &integrationLibrary{value: domain.Library{
		Notebooks: []domain.Notebook{{ID: book, Name: "Shared"}},
		Notes:     []domain.Note{{ID: noteID, Title: "N", Body: "b", NotebookID: &book, Status: domain.NoteStatusActive, Tags: []string{}, UpdatedAt: 1}},
	}}
	service := bridge.New(library, &integrationSettings{}, "")
	_, err := service.Configure(true, []string{book}, true, nil)
	require.NoError(t, err)
	session := service.NewSession()
	_, err = service.Dispatch(session, "hello", map[string]any{"name": "Agent", "project": "p"})
	require.NoError(t, err)
	note, err := service.Dispatch(session, "read_note", map[string]any{"noteId": noteID})
	require.NoError(t, err)

	_, err = service.Dispatch(session, "propose_set_note_status", map[string]any{"noteId": noteID, "version": note.(map[string]any)["version"], "status": "Later"})

	assert.Equal(t, "note:status:invalid", apperrors.AsApplication(err).Code())
	assert.EqualError(t, err, "Invalid note status.")
}
