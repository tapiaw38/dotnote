package engine

import (
	"cmp"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"path/filepath"
	"slices"
	"strings"
)

const (
	suggestDepth       = 8
	suggestDirectories = 3000
	suggestResults     = 5
)

type Candidate struct {
	Folder    string `json:"folder"`
	Matched   int    `json:"matched"`
	Identical int    `json:"identical"`
	Total     int    `json:"total"`
	Preferred bool   `json:"preferred"`
}

func (s *Service) searchRoot(folder, home string) (string, error) {
	nearest := filepath.Dir(folder)
	for !s.files.Available(nearest) && nearest != filepath.Dir(nearest) {
		nearest = filepath.Dir(nearest)
	}
	root := nearest
	for dir := nearest; ; dir = filepath.Dir(dir) {
		if s.files.IsRepository(dir) {
			root = dir
			break
		}
		if dir == filepath.Dir(dir) {
			break
		}
	}
	root = s.resolved(root)
	if root == filepath.Dir(root) || home != "" && within(s.resolved(home), root) {
		return "", apperrors.NewApplicationError(mappings.FolderSyncNoProjectError, nil)
	}
	return root, nil
}

func (s *Service) Suggest(notebookID string) ([]Candidate, error) {
	binding, ok := s.Binding(notebookID)
	if !ok {
		return nil, apperrors.NewApplicationError(mappings.FolderSyncNotLinkedError, nil)
	}
	found := []Candidate{}
	if s.files.Available(binding.Folder) || len(binding.Files) == 0 {
		return found, nil
	}
	s.mu.Lock()
	home, taken := s.home, []string{}
	for _, other := range s.bindings {
		if other.NotebookID != notebookID {
			taken = append(taken, s.resolved(other.Folder))
		}
	}
	s.mu.Unlock()
	root, err := s.searchRoot(binding.Folder, home)
	if err != nil {
		return found, nil
	}
	type pending struct {
		dir   string
		depth int
	}
	queue, visited := []pending{{root, 0}}, 0
	for len(queue) > 0 && visited < suggestDirectories {
		next := queue[0]
		queue = queue[1:]
		visited++
		if next.depth < suggestDepth {
			names, err := s.files.Subfolders(next.dir)
			if err != nil {
				continue
			}
			for _, name := range names {
				if strings.HasPrefix(name, ".") || name == "node_modules" {
					continue
				}
				queue = append(queue, pending{filepath.Join(next.dir, name), next.depth + 1})
			}
		}
		if slices.ContainsFunc(taken, func(other string) bool { return within(next.dir, other) || within(other, next.dir) }) {
			continue
		}
		candidate := Candidate{Folder: next.dir, Total: len(binding.Files)}
		for path, state := range binding.Files {
			body, exists, err := s.files.ReadNote(next.dir, path)
			if err != nil || !exists {
				continue
			}
			candidate.Matched++
			if hash(body) == state.Hash {
				candidate.Identical++
			}
		}
		if candidate.Identical > 0 && candidate.Matched*2 >= candidate.Total {
			found = append(found, candidate)
		}
	}
	slices.SortFunc(found, func(a, b Candidate) int {
		return cmp.Or(cmp.Compare(b.Identical, a.Identical), cmp.Compare(b.Matched, a.Matched), cmp.Compare(a.Folder, b.Folder))
	})
	if len(found) > suggestResults {
		found = found[:suggestResults]
	}
	if len(found) == 1 || len(found) > 1 && (found[0].Identical != found[1].Identical || found[0].Matched != found[1].Matched) {
		found[0].Preferred = true
	}
	return found, nil
}
