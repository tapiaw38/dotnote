package agent_test

import (
	"encoding/json"
	"strings"
	"testing"

	"dotnote/internal/usecases/agent"
	"dotnote/internal/usecases/agent/bridge"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStateListsProposalsWithoutTheirText(t *testing.T) {
	text := strings.Repeat("private text ", 1000)
	proposal := bridge.Proposal{ID: "p", NotebookID: "b", NoteID: "n", Title: "Plan", Kind: "patch", Before: text, After: text, Expected: &bridge.NoteSnapshot{Body: text}, Name: "agent", SessionID: "s", CreatedAt: 5, Busy: true, Link: &bridge.FolderLink{Name: "x"}}

	encoded, err := json.Marshal(agent.ToStateOutputData(bridge.State{Pending: []bridge.Proposal{proposal}}).Pending)

	require.NoError(t, err)
	assert.JSONEq(t, `[{"id":"p","notebookId":"b","noteId":"n","title":"Plan","kind":"patch","name":"agent","sessionId":"s","createdAt":5,"busy":true}]`, string(encoded))
}
