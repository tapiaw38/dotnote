package bridge

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
)

type ProposalStore interface {
	Load() ([]byte, error)
	Save([]byte) error
	Clear() error
}

func (s *Service) restorePendingLocked() {
	if s.proposalStore == nil {
		return
	}
	data, err := s.proposalStore.Load()
	if errors.Is(err, os.ErrNotExist) {
		s.proposalsLoaded = true
		return
	}
	if err != nil {
		reportProposalStorageError("load", err)
		return
	}
	s.proposalsLoaded = true
	var proposals []Proposal
	if err := json.Unmarshal(data, &proposals); err != nil {
		clearProposalStore(s.proposalStore)
		return
	}
	valid := make([]Proposal, 0, len(proposals))
	for _, proposal := range proposals {
		if validStoredProposal(proposal) {
			proposal.Busy = false
			valid = append(valid, proposal)
		}
	}
	slices.SortFunc(valid, func(left, right Proposal) int {
		return cmp.Compare(left.CreatedAt, right.CreatedAt)
	})
	if len(valid) > maxPending {
		valid = valid[len(valid)-maxPending:]
	}
	for index := range valid {
		proposal := valid[index]
		s.pending[proposal.ID] = &proposal
	}
	s.persistPendingLocked()
}

func validStoredProposal(proposal Proposal) bool {
	if proposal.ID == "" || proposal.NotebookID == "" || proposal.CreatedAt <= 0 || proposal.Name == "" {
		return false
	}
	if proposal.Kind == "create" {
		return proposal.NoteID == "" && proposal.Expected == nil
	}
	if proposal.Kind != "patch" && proposal.Kind != "status" {
		return false
	}
	return proposal.NoteID != "" && proposal.Expected != nil && proposal.Expected.ID == proposal.NoteID
}

func (s *Service) persistPendingLocked() {
	if s.proposalStore == nil {
		return
	}
	if !s.proposalsLoaded {
		s.restorePendingLocked()
		if !s.proposalsLoaded {
			return
		}
	}
	proposals := make([]Proposal, 0, len(s.pending))
	for _, proposal := range s.pending {
		if proposal.Link == nil && validStoredProposal(*proposal) {
			copy := *proposal
			copy.Busy = false
			proposals = append(proposals, copy)
		}
	}
	if len(proposals) == 0 {
		clearProposalStore(s.proposalStore)
		return
	}
	data, err := json.Marshal(proposals)
	if err != nil {
		reportProposalStorageError("encode", err)
		return
	}
	if err := s.proposalStore.Save(data); err != nil {
		reportProposalStorageError("save", err)
	}
}

func (s *Service) clearPendingLocked() {
	s.pending = map[string]*Proposal{}
	if s.proposalStore != nil {
		s.proposalsLoaded = true
		clearProposalStore(s.proposalStore)
	}
}

func clearProposalStore(store ProposalStore) {
	if err := store.Clear(); err != nil {
		reportProposalStorageError("clear", err)
	}
}

func reportProposalStorageError(operation string, err error) {
	slog.Error("agent proposal storage operation failed", "operation", operation, "errorType", fmt.Sprintf("%T", err))
}
