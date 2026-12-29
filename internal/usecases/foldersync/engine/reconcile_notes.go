package engine

import (
	"maps"
	"slices"

	"dotnote/internal/domain"
)

func (r *reconciliation) indexNotebooks() {
	r.books = map[string]domain.Notebook{}
	for _, b := range r.data.Notebooks {
		r.books[b.ID] = b
	}
	r.subtree = map[string]bool{r.binding.NotebookID: true}
	for changed := true; changed; {
		changed = false
		for _, b := range r.data.Notebooks {
			if b.ParentID != nil && r.subtree[*b.ParentID] && !r.subtree[b.ID] {
				r.subtree[b.ID] = true
				changed = true
			}
		}
	}
}

func (r *reconciliation) computeNotePaths() {
	r.computed = map[int]string{}
	r.ids = map[string]int{}
	for i, n := range r.data.Notes {
		if n.DeletedAt == nil && n.NotebookID != nil && r.subtree[*n.NotebookID] && !r.skip[n.ID] && !n.ConflictCopy {
			if p := notePath(r.books, r.binding.NotebookID, n); p != "" {
				p = r.spell(p)
				if legacy := r.spell(noteFile(legacySafe, r.books, r.binding.NotebookID, n)); legacy != p {
					if _, exists := r.external[legacy]; exists {
						p = legacy
					}
				}
				r.computed[i], r.ids[n.ID] = p, i
			}
		}
	}
}

func (r *reconciliation) boundFiles() map[int]string {
	bound := map[int]string{}
	for p, state := range r.binding.Files {
		i, ok := r.ids[state.NoteID]
		if _, exists := r.external[p]; !ok || !exists {
			continue
		}
		if _, exists := r.external[r.computed[i]]; exists && r.computed[i] != p {
			continue
		}
		if current, ok := bound[i]; !ok || p == r.computed[i] || current != r.computed[i] && p < current {
			bound[i] = p
		}
	}
	return bound
}

func (r *reconciliation) matchNotes() {
	bound := r.boundFiles()
	local := map[string]int{}
	for i, p := range bound {
		local[p] = i
	}
	for i := range r.data.Notes {
		p, ok := r.computed[i]
		if _, isBound := bound[i]; !ok || isBound {
			continue
		}
		if j, taken := local[p]; taken && bound[j] == p {
			continue
		}
		local[p] = i
	}
	for p := range local {
		if r.binding.Only != nil && !slices.Contains(r.binding.Only, p) {
			delete(local, p)
		}
	}
	if len(r.binding.Only) == 1 && len(local) == 1 {
		for _, i := range local {
			local = map[string]int{r.binding.Only[0]: i}
		}
	}
	r.local = local
}

func (r *reconciliation) prepareStates() {
	if r.binding.Files == nil {
		r.binding.Files = map[string]FileState{}
	}
	for p, state := range r.binding.Files {
		if state.Skip {
			delete(r.local, p)
		}
		state.Missing = false
		r.binding.Files[p] = state
	}
}

func (r *reconciliation) holdMissing() {
	placed := map[int]bool{}
	for p, i := range r.local {
		if _, exists := r.external[p]; exists {
			placed[i] = true
		}
	}
	gone := map[int]string{}
	for _, p := range slices.Sorted(maps.Keys(r.binding.Files)) {
		state := r.binding.Files[p]
		i, ok := r.ids[state.NoteID]
		if _, exists := r.external[p]; !ok || exists || state.Skip || placed[i] {
			continue
		}
		if _, chosen := gone[i]; !chosen || p == r.computed[i] {
			gone[i] = p
		}
	}
	for p, i := range r.local {
		if _, waiting := gone[i]; waiting {
			delete(r.local, p)
		}
	}
	for _, p := range gone {
		state := r.binding.Files[p]
		state.Missing = true
		r.binding.Files[p] = state
		delete(r.local, p)
	}
}
