package engine

import (
	"context"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"maps"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	foldersyncStore "dotnote/internal/adapters/datasources/foldersync"
	"dotnote/internal/domain"
)

type Image = foldersyncStore.LinkedImage

var errNoImage = apperrors.NewApplicationError(mappings.FolderSyncNoImageError, nil)

var (
	scheme      = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
	imageSuffix = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true}
)

func (s *Service) NoteImage(noteID, dest string, probe bool) (Image, error) {
	return s.NoteImages(noteID)(dest, probe)
}

func (s *Service) NoteImages(noteID string) func(dest string, probe bool) (Image, error) {
	var folder, file string
	var looked, found bool
	return func(dest string, probe bool) (Image, error) {
		if !looked {
			folder, file, found = s.noteFileOf(noteID)
			looked = true
		}
		if !found {
			return Image{}, errNoImage
		}
		rel, ok := imagePath(file, dest)
		if !ok {
			return Image{}, errNoImage
		}
		image, err := s.files.ReadImage(folder, rel, probe)
		if err != nil {
			return Image{}, errNoImage
		}
		return image, nil
	}
}

func (s *Service) noteFileOf(noteID string) (string, string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lib, err := s.library.GetLibrary(context.Background())
	if err != nil {
		return "", "", false
	}
	at := slices.IndexFunc(lib.Notes, func(n domain.Note) bool { return n.ID == noteID && n.DeletedAt == nil })
	if at < 0 || lib.Notes[at].NotebookID == nil || lib.Notes[at].ConflictCopy {
		return "", "", false
	}
	books := map[string]domain.Notebook{}
	for _, book := range lib.Notebooks {
		books[book.ID] = book
	}
	for _, id := range parents(books, *lib.Notes[at].NotebookID) {
		for _, b := range s.bindings {
			if b.NotebookID != id || b.State == StatePaused || skipped(b, noteID) || !s.files.Available(b.Folder) {
				continue
			}
			var found []string
			for _, p := range slices.Sorted(maps.Keys(b.Files)) {
				if state := b.Files[p]; state.NoteID != noteID || state.Missing {
					continue
				}
				if _, exists, err := s.files.ReadNote(b.Folder, p); err == nil && exists {
					found = append(found, p)
				}
			}
			if len(found) == 1 {
				return b.Folder, found[0], true
			}
			if len(found) > 1 {
				return "", "", false
			}
		}
	}
	return "", "", false
}

func imagePath(file, dest string) (string, bool) {
	decoded := dest
	if value, err := url.PathUnescape(dest); err == nil {
		decoded = value
	}
	for _, v := range []string{dest, decoded} {
		if v == "" || scheme.MatchString(v) || strings.HasPrefix(v, "/") || strings.ContainsAny(v, "\\\x00") {
			return "", false
		}
	}
	rel := path.Join(path.Dir(file), decoded)
	if rel == ".." || strings.HasPrefix(rel, "../") || !imageSuffix[strings.ToLower(path.Ext(rel))] {
		return "", false
	}
	return rel, true
}
