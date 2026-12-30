package bridge

import (
	"cmp"
	"encoding/json"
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
	links := map[string]*Proposal{}
	for id, proposal := range s.pending {
		if proposal.Link != nil {
			links[id] = proposal
		}
	}
	s.pending = links
	data, err := s.proposalStore.Load()
	if err != nil {
		_ = s.proposalStore.Clear()
		return
	}
	var proposals []Proposal
	if json.Unmarshal(data, &proposals) != nil {
		_ = s.proposalStore.Clear()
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
	proposals := make([]Proposal, 0, len(s.pending))
	for _, proposal := range s.pending {
		if proposal.Link == nil && validStoredProposal(*proposal) {
			copy := *proposal
			copy.Busy = false
			proposals = append(proposals, copy)
		}
	}
	if len(proposals) == 0 {
		_ = s.proposalStore.Clear()
		return
	}
	data, err := json.Marshal(proposals)
	if err == nil {
		_ = s.proposalStore.Save(data)
	}
}

func (s *Service) clearPendingLocked() {
	s.pending = map[string]*Proposal{}
	if s.proposalStore != nil {
		_ = s.proposalStore.Clear()
	}
}
