package engine

import "dotnote/internal/domain"

func referencedBlobs(lib *domain.Library, files Files) map[string]bool {
	seen := map[string]bool{}
	if files == nil || lib == nil {
		return seen
	}
	add := func(body string) {
		for _, id := range files.ReferencedIDs(body) {
			seen[id] = true
		}
	}
	for _, note := range lib.Notes {
		add(note.Body)
	}
	for _, template := range lib.Templates {
		add(template.Body)
	}
	return seen
}
