package cloudsync

import (
	"context"

	"dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/domain"
)

type unusedMatch struct {
	id    string
	title string
	at    float64
}

func (s *Service) unusedIndex(ctx context.Context) map[string]unusedMatch {
	out := map[string]unusedMatch{}
	key, err := s.secrets.LoadLibraryKey()
	if err != nil {
		return out
	}
	lib, err := s.store.GetLibrary(ctx)
	if err != nil || lib == nil {
		return out
	}
	ids := s.candidateIDs(ctx, lib)
	for _, id := range ids {
		entity := key.BlobEntityID(id)
		match := lastCitation(lib, s.files, id)
		if prev, ok := out[entity]; !ok || match.at >= prev.at {
			out[entity] = match
		}
	}
	return out
}

func (s *Service) candidateIDs(ctx context.Context, lib *domain.Library) []string {
	seen := map[string]bool{}
	add := func(id string) {
		if id != "" {
			seen[id] = true
		}
	}
	if s.files != nil {
		for _, note := range lib.Notes {
			for _, id := range s.files.ReferencedIDs(note.Body) {
				add(id)
			}
			for _, revision := range note.Revisions {
				for _, id := range s.files.ReferencedIDs(revision.Body) {
					add(id)
				}
			}
		}
		for _, template := range lib.Templates {
			for _, id := range s.files.ReferencedIDs(template.Body) {
				add(id)
			}
		}
	}
	if lister, ok := s.files.(interface {
		List() ([]attachments.CleanupFile, error)
	}); ok {
		if files, err := lister.List(); err == nil {
			for _, file := range files {
				add(file.ID)
			}
		}
	}
	if aliases, ok := s.store.(interface {
		ListAttachmentAliases(context.Context) (map[string]string, error)
	}); ok {
		if rows, err := aliases.ListAttachmentAliases(ctx); err == nil {
			for source, stored := range rows {
				add(source)
				add(stored)
			}
		}
	}
	ids := make([]string, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	return ids
}

func lastCitation(lib *domain.Library, files interface{ ReferencedIDs(string) []string }, id string) unusedMatch {
	match := unusedMatch{id: id}
	if files == nil {
		return match
	}
	for _, note := range lib.Notes {
		if cites(files, note.Body, id) && note.UpdatedAt >= match.at {
			match.title = note.Title
			match.at = note.UpdatedAt
		}
		for _, revision := range note.Revisions {
			at := revision.SavedAt
			if at == 0 {
				at = revision.UpdatedAt
			}
			if cites(files, revision.Body, id) && at >= match.at {
				match.title = note.Title
				match.at = at
			}
		}
	}
	return match
}

func cites(files interface{ ReferencedIDs(string) []string }, body, id string) bool {
	for _, item := range files.ReferencedIDs(body) {
		if item == id {
			return true
		}
	}
	return false
}
