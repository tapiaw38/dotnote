package bridge

import (
	"errors"
	"testing"

	"dotnote/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestPendingBodiesIncludesMemoryOnlyProposals(t *testing.T) {
	fixture := newAgentFixture(t, domain.Note{ID: "note", Title: "Note", Body: "before", Status: domain.NoteStatusActive, UpdatedAt: 1})
	store := &memoryProposalStore{loadErr: errors.New("cannot read")}
	fixture.svc.SetProposalStore(store)
	require.Error(t, fixture.svc.WithPendingBodies(func([]string) error { t.Fatal("called with unreadable proposals"); return nil }))
	fixture.svc.mu.Lock()
	fixture.svc.proposalsLoaded = true
	fixture.svc.pending["memory"] = &Proposal{After: "memory-only", Link: &FolderLink{}}
	fixture.svc.mu.Unlock()
	require.NoError(t, fixture.svc.WithPendingBodies(func(bodies []string) error {
		require.Contains(t, bodies, "memory-only")
		return nil
	}))
}
