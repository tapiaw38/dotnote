package engine

import (
	"crypto/sha256"
	"dotnote/internal/adapters/datasources/markdownio"
	"encoding/hex"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"dotnote/internal/domain"
)

func (s *Service) speller() func(string) string {
	spelled := map[string]string{}
	return func(p string) string {
		key := s.files.PathKey(p)
		if known, ok := spelled[key]; ok {
			return known
		}
		spelled[key] = p
		return p
	}
}

func (s *Service) filePath(binding Binding, noteID, computed string) string {
	for _, p := range slices.Sorted(maps.Keys(binding.Files)) {
		if !binding.Files[p].Skip && s.files.PathKey(p) == s.files.PathKey(computed) {
			computed = p
			break
		}
	}
	exists := func(p string) bool {
		_, ok, err := s.files.ReadNote(binding.Folder, p)
		return err == nil && ok
	}
	if exists(computed) {
		return computed
	}
	var synced []string
	for _, p := range slices.Sorted(maps.Keys(binding.Files)) {
		if state := binding.Files[p]; state.NoteID == noteID && !state.Skip {
			if exists(p) {
				return p
			}
			synced = append(synced, p)
		}
	}
	if len(synced) > 0 && !slices.Contains(synced, computed) {
		return synced[0]
	}
	return computed
}

func skipped(binding Binding, noteID string) bool {
	for _, state := range binding.Files {
		if state.Skip && state.NoteID == noteID {
			return true
		}
	}
	return false
}

func relative(f markdownio.ImportFile) string {
	if f.RelativePath != "" {
		return filepath.ToSlash(f.RelativePath)
	}
	return strings.Join(append(f.Sections, f.Title+".md"), "/")
}

func hash(v string) string { x := sha256.Sum256([]byte(v)); return hex.EncodeToString(x[:]) }

func NotebookFolderName(name string) string { return safe(name) }

func safe(v string) string {
	return cleanName(v, func(v string) int {
		n := 100
		for n > 0 && !utf8.RuneStart(v[n]) {
			n--
		}
		return n
	})
}

func legacySafe(v string) string {
	return cleanName(v, func(string) int { return 100 })
}

func cleanName(v string, cut func(string) int) string {
	v = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\\|?*`, r) || r < 32 {
			return '-'
		}
		return r
	}, v)
	v = strings.TrimRight(v, ". ")
	if len(v) > 100 {
		v = v[:cut(v)]
	}
	if v == "" {
		return "Untitled"
	}
	if !filepath.IsLocal(v) {
		return "_" + v
	}
	return v
}

func notePath(books map[string]domain.Notebook, root string, n domain.Note) string {
	return noteFile(safe, books, root, n)
}

func noteFile(safe func(string) string, books map[string]domain.Notebook, root string, n domain.Note) string {
	parts := []string{safe(n.Title) + ".md"}
	id := n.NotebookID
	for id != nil && *id != root {
		b, ok := books[*id]
		if !ok {
			return ""
		}
		parts = append([]string{safe(b.Name)}, parts...)
		id = b.ParentID
	}
	if id == nil {
		return ""
	}
	return strings.Join(parts, "/")
}
