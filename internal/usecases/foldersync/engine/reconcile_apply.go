package engine

import (
	"dotnote/internal/adapters/datasources/markdownio"
	"dotnote/internal/domain"

	"github.com/google/uuid"
)

func (r *reconciliation) paths() map[string]bool {
	paths := map[string]bool{}
	for p := range r.external {
		paths[p] = true
	}
	for p := range r.local {
		paths[p] = true
	}
	for p, state := range r.binding.Files {
		if !state.Skip {
			paths[p] = true
		}
	}
	return paths
}

func (s *Service) applyPaths(r *reconciliation) (bool, error) {
	r.binding.Conflicts = 0
	changedData := false
	for p := range r.paths() {
		f, fok := r.external[p]
		i, lok := r.local[p]
		var changed bool
		var err error
		if fok && lok {
			changed, err = s.mergePath(r, p, f, i)
		} else if fok && !lok {
			changed, err = r.importPath(p, f)
		} else if !fok && lok {
			err = s.exportPath(r, p, i)
		}
		if err != nil {
			return false, err
		}
		changedData = changedData || changed
	}
	return changedData, nil
}

func (s *Service) mergePath(r *reconciliation, p string, f markdownio.ImportFile, i int) (bool, error) {
	prior, pok := r.binding.Files[p]
	eh, lh := hash(f.Body), hash(r.data.Notes[i].Body)
	if !pok {
		state := FileState{NoteID: r.data.Notes[i].ID, Hash: eh, Conflict: eh != lh}
		if state.Conflict {
			r.binding.Conflicts++
		}
		r.binding.Files[p] = state
		return false, nil
	}
	ec, lc := eh != prior.Hash, lh != prior.Hash
	if ec && lc && eh != lh {
		r.binding.Conflicts++
		prior.Conflict = true
		r.binding.Files[p] = prior
		return false, nil
	}
	if prior.Conflict && eh != lh {
		r.binding.Conflicts++
		return false, nil
	}
	changed := false
	if ec && !lc {
		r.data.Notes[i].Body = f.Body
		r.data.Notes[i].UpdatedAt = f.UpdatedAt
		changed = true
	} else if lc && !ec {
		if err := s.files.WriteNote(r.binding.Folder, p, r.data.Notes[i].Body); err != nil {
			return false, err
		}
	}
	r.binding.Files[p] = FileState{NoteID: r.data.Notes[i].ID, Hash: hash(r.data.Notes[i].Body)}
	return changed, nil
}

func (r *reconciliation) importPath(p string, f markdownio.ImportFile) (bool, error) {
	if r.unlisted[p] || isTrashed(r.data, r.binding.Files[p].NoteID) {
		return false, nil
	}
	id := uuid.NewString()
	parent, err := ensureBooks(r.data, r.binding.NotebookID, f.Sections)
	if err != nil {
		return false, err
	}
	at := f.UpdatedAt
	r.data.Notes = append(r.data.Notes, domain.Note{ID: id, NotebookID: &parent, Title: f.Title, Body: f.Body, Tags: []string{}, Status: "Active", CreatedAt: &at, UpdatedAt: at})
	r.binding.Files[p] = FileState{NoteID: id, Hash: hash(f.Body)}
	return true, nil
}

func (s *Service) exportPath(r *reconciliation, p string, i int) error {
	if err := s.files.WriteNote(r.binding.Folder, p, r.data.Notes[i].Body); err != nil {
		return err
	}
	r.binding.Files[p] = FileState{NoteID: r.data.Notes[i].ID, Hash: hash(r.data.Notes[i].Body)}
	return nil
}

func isTrashed(l *domain.Library, id string) bool {
	for _, n := range l.Notes {
		if n.ID == id && n.DeletedAt != nil {
			return true
		}
	}
	return false
}

func ensureBooks(l *domain.Library, root string, sections []string) (string, error) {
	parent := root
	for _, name := range sections {
		found := ""
		for _, b := range l.Notebooks {
			if b.ParentID != nil && *b.ParentID == parent && b.Name == name {
				found = b.ID
				break
			}
		}
		if found == "" {
			found = uuid.NewString()
			p := parent
			l.Notebooks = append(l.Notebooks, domain.Notebook{ID: found, Name: name, ParentID: &p})
		}
		parent = found
	}
	return parent, nil
}
