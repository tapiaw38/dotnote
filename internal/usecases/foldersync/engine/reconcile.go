package engine

import (
	"dotnote/internal/adapters/datasources/markdownio"
	"maps"
	"slices"

	"dotnote/internal/domain"
)

type reconciliation struct {
	binding  *Binding
	data     *domain.Library
	spell    func(string) string
	external map[string]markdownio.ImportFile
	unlisted map[string]bool
	skip     map[string]bool
	books    map[string]domain.Notebook
	subtree  map[string]bool
	computed map[int]string
	ids      map[string]int
	local    map[string]int
}

func (s *Service) reconcile(binding *Binding, data *domain.Library, scan markdownio.ImportScan, restore bool) (bool, error) {
	r := &reconciliation{binding: binding, data: data, spell: s.speller()}
	r.readScan(scan)
	r.indexNotebooks()
	r.restoreSplitNames()
	r.dropSkipped()
	for _, p := range slices.Sorted(maps.Keys(binding.Files)) {
		r.spell(p)
	}
	r.computeNotePaths()
	if err := s.readUnlisted(r); err != nil {
		return false, err
	}
	r.matchNotes()
	r.prepareStates()
	if !restore {
		r.holdMissing()
	}
	return s.applyPaths(r)
}
