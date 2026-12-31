package bridge

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func storedProposals(t *testing.T, store *memoryProposalStore) []string {
	t.Helper()
	var proposals []Proposal
	require.NoError(t, json.Unmarshal(store.data, &proposals))
	return proposalIDs(proposals)
}

func createProposal(t *testing.T, id string) []byte {
	t.Helper()
	data, err := json.Marshal([]Proposal{{ID: id, NotebookID: "shared", Title: "N", Kind: "create", After: "body", Name: "agent", CreatedAt: 10}})
	require.NoError(t, err)
	return data
}

func TestSuspendedProposalsSurviveEnablingAccessAgain(t *testing.T) {
	fixture := newAgentFixture(t)
	store := &memoryProposalStore{data: createProposal(t, "waiting")}
	fixture.svc.SetProposalStore(store)
	fixture.configure(true, false)

	fixture.svc.Suspend()
	require.Equal(t, []string{"waiting"}, proposalIDs(fixture.svc.Get().Pending))
	_, err := fixture.svc.Accept("waiting")
	require.Error(t, err, "suspended access grants nothing")
	require.Equal(t, []string{"waiting"}, storedProposals(t, store))

	fixture.configure(true, false)
	require.Equal(t, []string{"waiting"}, storedProposals(t, store))
	_, err = fixture.svc.Accept("waiting")
	require.NoError(t, err)
	require.True(t, store.cleared)
}

func TestDisablingSuspendedAccessClearsProposals(t *testing.T) {
	fixture := newAgentFixture(t)
	store := &memoryProposalStore{data: createProposal(t, "waiting")}
	fixture.svc.SetProposalStore(store)
	fixture.configure(true, false)
	fixture.svc.Suspend()

	_, err := fixture.svc.Configure(false, nil, false, nil)

	require.NoError(t, err)
	require.Empty(t, fixture.svc.Get().Pending)
	require.True(t, store.cleared)
}

func TestUnreadableProposalFileIsNotOverwritten(t *testing.T) {
	fixture := newAgentFixture(t)
	store := &memoryProposalStore{data: createProposal(t, "waiting"), loadErr: errors.New("temporarily unavailable")}
	fixture.svc.SetProposalStore(store)
	fixture.configure(true, false)
	fixture.connect()
	created := fixture.call("propose_create_note", map[string]any{"notebookId": "shared", "title": "New", "body": "x"})
	newID := created["proposalId"].(string)
	require.Equal(t, []string{"waiting"}, storedProposals(t, store))

	store.loadErr = nil
	fixture.configure(true, false)

	require.ElementsMatch(t, []string{"waiting", newID}, proposalIDs(fixture.svc.Get().Pending))
	require.ElementsMatch(t, []string{"waiting", newID}, storedProposals(t, store))
}
