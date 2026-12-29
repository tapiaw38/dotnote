package engine

import (
	"dotnote/internal/adapters/datasources/markdownio"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"maps"
	"slices"
	"strings"

	"dotnote/internal/domain"
)

func rematch(binding *Binding, scan markdownio.ImportScan) {
	external := map[string]string{}
	externalHashes := map[string]int{}
	for _, f := range scan.Files {
		external[relative(f)] = hash(f.Body)
		externalHashes[hash(f.Body)]++
	}
	knownHashes := map[string]int{}
	for _, state := range binding.Files {
		knownHashes[state.Hash]++
	}
	found := map[string]string{}
	for p, h := range external {
		if _, known := binding.Files[p]; !known {
			found[h] = p
		}
	}
	for _, p := range slices.Sorted(maps.Keys(binding.Files)) {
		state := binding.Files[p]
		if _, present := external[p]; present || knownHashes[state.Hash] != 1 || externalHashes[state.Hash] != 1 {
			continue
		}
		if q, ok := found[state.Hash]; ok {
			binding.Files[q] = state
			delete(binding.Files, p)
			if i := slices.Index(binding.Only, p); i >= 0 {
				binding.Only[i] = q
			}
		}
	}
}

type relinked struct {
	binding Binding
	preview RelinkPreview
	books   []string
	notes   map[string]bool
	edited  map[string]edited
}

type edited struct {
	before domain.Note
	body   string
}

func (r relinked) remove(data *domain.Library) error {
	data.Notes = slices.DeleteFunc(data.Notes, func(n domain.Note) bool { return r.notes[n.ID] })
	data.Notebooks = slices.DeleteFunc(data.Notebooks, func(b domain.Notebook) bool { return slices.Contains(r.books, b.ID) })
	for i, note := range data.Notes {
		if old, ok := r.edited[note.ID]; ok && note.Body == old.body {
			data.Notes[i].Body, data.Notes[i].UpdatedAt = old.before.Body, old.before.UpdatedAt
		}
	}
	return nil
}

func (s *Service) apply(data *domain.Library, req RelinkRequest, log *journal) (relinked, error) {
	index, folder, err := s.checkRelink(data, req)
	if err != nil {
		return relinked{}, err
	}
	scan, err := s.scanner.ScanFolder(folder)
	if err != nil {
		return relinked{}, err
	}
	next := s.bindings[index]
	next.Folder, next.Files, next.Only = folder, maps.Clone(next.Files), slices.Clone(next.Only)
	if next.Files == nil {
		next.Files = map[string]FileState{}
	}
	result := relinked{preview: RelinkPreview{Previous: s.bindings[index].Folder, Folder: folder, Subfolders: []string{}}, notes: map[string]bool{}, edited: map[string]edited{}, books: []string{}}
	rematch(&next, scan)
	present := map[string]bool{}
	for _, f := range scan.Files {
		present[relative(f)] = true
	}
	for p, state := range next.Files {
		if state.Skip {
			continue
		}
		result.preview.Known++
		if present[p] {
			result.preview.Matched++
		}
	}
	notes := map[string]domain.Note{}
	for _, note := range data.Notes {
		notes[note.ID] = note
	}
	books := map[string]bool{}
	for _, book := range data.Notebooks {
		books[book.ID] = true
	}
	if _, err := s.reconcile(&next, data, scan, true); err != nil {
		return relinked{}, apperrors.NewApplicationError(mappings.FolderSyncRelinkError, nil)
	}
	for _, note := range data.Notes {
		old, existed := notes[note.ID]
		switch {
		case !existed:
			result.notes[note.ID] = true
		case old.Body != note.Body:
			result.edited[note.ID] = edited{before: old, body: note.Body}
		}
	}
	byID := map[string]domain.Notebook{}
	for _, book := range data.Notebooks {
		byID[book.ID] = book
	}
	for _, book := range data.Notebooks {
		if !books[book.ID] {
			result.books = append(result.books, book.ID)
			names := []string{}
			for _, id := range parents(byID, book.ID) {
				if id == req.NotebookID {
					break
				}
				names = append([]string{byID[id].Name}, names...)
			}
			result.preview.Subfolders = append(result.preview.Subfolders, strings.Join(names, "/"))
		}
	}
	slices.Sort(result.preview.Subfolders)
	next.State, next.LastError = StateActive, ""
	result.binding = next
	result.preview.Created, result.preview.Updated = len(log.created), len(log.previous)
	result.preview.Edited, result.preview.Imported = len(result.edited), len(result.notes)
	result.preview.Conflicts = next.Conflicts
	return result, nil
}
