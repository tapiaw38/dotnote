package engine

import (
	"dotnote/internal/adapters/datasources/markdownio"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"dotnote/internal/domain"
)

func within(path, dir string) bool {
	relative, err := filepath.Rel(dir, path)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func printable(value string) bool {
	return !strings.ContainsFunc(value, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == '\u2028' || r == '\u2029'
	})
}

func (s *Service) resolved(path string) string {
	if real, err := s.files.Resolve(path); err == nil {
		return real
	}
	return filepath.Clean(path)
}

func (s *Service) linkable(folder, except string) (string, error) {
	if !filepath.IsAbs(folder) || !printable(folder) {
		return "", apperrors.NewApplicationError(mappings.FolderSyncFolderInvalidError, nil)
	}
	real, err := s.files.Resolve(folder)
	if err != nil || !printable(real) {
		return "", apperrors.NewApplicationError(mappings.FolderSyncFolderNotFoundError, nil)
	}
	if real == filepath.Dir(real) || s.home != "" && within(s.resolved(s.home), real) {
		return "", apperrors.NewApplicationError(mappings.FolderSyncRootForbiddenError, nil)
	}
	for _, part := range strings.Split(filepath.ToSlash(real), "/") {
		if strings.HasPrefix(part, ".") {
			return "", apperrors.NewApplicationError(mappings.FolderSyncHiddenForbiddenError, nil)
		}
	}
	for _, dir := range s.files.SystemFolders() {
		if within(real, dir) {
			return "", apperrors.NewApplicationError(mappings.FolderSyncSystemForbiddenError, nil)
		}
	}
	for _, dir := range s.private {
		if dir == "" {
			continue
		}
		if dir = s.resolved(dir); within(real, dir) || within(dir, real) {
			return "", apperrors.NewApplicationError(mappings.FolderSyncPrivateForbiddenError, nil)
		}
	}
	for _, binding := range s.bindings {
		if binding.NotebookID == except {
			continue
		}
		if other := s.resolved(binding.Folder); within(real, other) || within(other, real) {
			return "", apperrors.NewApplicationError(mappings.FolderSyncOverlapError, nil)
		}
	}
	return real, nil
}

func parents(books map[string]domain.Notebook, id string) []string {
	chain := []string{}
	for seen := map[string]bool{}; !seen[id]; {
		book, ok := books[id]
		if !ok {
			break
		}
		seen[id] = true
		chain = append(chain, id)
		if book.ParentID == nil {
			break
		}
		id = *book.ParentID
	}
	return chain
}

func (s *Service) checkLink(data *domain.Library, req LinkRequest) (LinkPreview, markdownio.ImportScan, error) {
	none := markdownio.ImportScan{}
	fail := func(details mappings.ErrorDetails) (LinkPreview, markdownio.ImportScan, error) {
		return LinkPreview{}, none, apperrors.NewApplicationError(details, nil)
	}
	books := map[string]domain.Notebook{}
	for _, book := range data.Notebooks {
		books[book.ID] = book
	}
	if _, ok := books[req.NotebookID]; !ok {
		return fail(mappings.FolderSyncNotebookNotFoundError)
	}
	if req.Name != "" {
		if req.Name != strings.TrimSpace(req.Name) || len(req.Name) > 80 || !printable(req.Name) || strings.ContainsAny(req.Name, `/\`) || strings.HasPrefix(req.Name, ".") {
			return fail(mappings.FolderSyncNameInvalidError)
		}
		for _, book := range data.Notebooks {
			if book.ParentID != nil && *book.ParentID == req.NotebookID && strings.EqualFold(safe(book.Name), safe(req.Name)) {
				return fail(mappings.FolderSyncNameTakenError)
			}
		}
	}
	for _, binding := range s.bindings {
		above := slices.Contains(parents(books, req.NotebookID), binding.NotebookID)
		below := req.Name == "" && slices.Contains(parents(books, binding.NotebookID), req.NotebookID)
		if above || below {
			return fail(mappings.FolderSyncNotebookLinkedError)
		}
	}
	folder, err := s.linkable(req.Folder, "")
	if err != nil {
		return LinkPreview{}, none, err
	}
	scan, err := s.scanner.ScanFolder(folder)
	if err != nil {
		return LinkPreview{}, none, err
	}
	preview := LinkPreview{Folder: folder, Files: len(scan.Files), Subfolders: []string{}}
	paths := map[string]bool{}
	missing := map[string]bool{}
	for _, file := range scan.Files {
		paths[s.files.PathKey(relative(file))] = true
		parent, known := req.NotebookID, req.Name == ""
		for depth, name := range file.Sections {
			if known {
				known = false
				for _, book := range data.Notebooks {
					if book.ParentID != nil && *book.ParentID == parent && book.Name == name {
						parent, known = book.ID, true
						break
					}
				}
			}
			if !known {
				missing[strings.Join(file.Sections[:depth+1], "/")] = true
			}
		}
	}
	preview.Subfolders = append(preview.Subfolders, slices.Sorted(maps.Keys(missing))...)
	if req.Name == "" {
		for _, note := range data.Notes {
			if note.DeletedAt == nil && !note.ConflictCopy && note.NotebookID != nil && slices.Contains(parents(books, *note.NotebookID), req.NotebookID) {
				if path := notePath(books, req.NotebookID, note); path != "" && !paths[s.files.PathKey(path)] {
					preview.Exports++
				}
			}
		}
	}
	return preview, scan, nil
}
