package engine

import (
	"dotnote/internal/adapters/datasources/markdownio"
	"encoding/json"
	"maps"
	"slices"
	"time"
	"unicode/utf8"
)

func (r *reconciliation) readScan(scan markdownio.ImportScan) {
	r.external = map[string]markdownio.ImportFile{}
	for _, f := range scan.Files {
		path := r.spell(relative(f))
		if r.binding.Only == nil || slices.Contains(r.binding.Only, path) {
			r.external[path] = f
		}
	}
}

func (r *reconciliation) restoreSplitNames() {
	for p := range r.external {
		if utf8.ValidString(p) {
			continue
		}
		var stored string
		if raw, err := json.Marshal(p); err == nil && json.Unmarshal(raw, &stored) == nil {
			if state, ok := r.binding.Files[stored]; ok {
				r.binding.Files[p] = state
				delete(r.binding.Files, stored)
			}
		}
	}
}

func (r *reconciliation) dropSkipped() {
	r.skip = map[string]bool{}
	for p, state := range r.binding.Files {
		if state.Skip {
			r.skip[state.NoteID] = true
			delete(r.external, p)
		}
	}
}

func (s *Service) readUnlisted(r *reconciliation) error {
	candidates := slices.Collect(maps.Values(r.computed))
	for p, state := range r.binding.Files {
		if _, ok := r.ids[state.NoteID]; ok {
			candidates = append(candidates, p)
		}
	}
	r.unlisted = map[string]bool{}
	for _, p := range candidates {
		if _, listed := r.external[p]; listed || r.binding.Files[p].Skip || r.binding.Only != nil && !slices.Contains(r.binding.Only, p) || r.spell(p) != p {
			continue
		}
		body, exists, err := s.files.ReadNote(r.binding.Folder, p)
		if err != nil {
			return err
		}
		if exists {
			r.external[p] = markdownio.ImportFile{Body: body, UpdatedAt: float64(time.Now().UnixMilli())}
			r.unlisted[p] = true
		}
	}
	return nil
}
