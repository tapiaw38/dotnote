package library

import (
	"dotnote/internal/domain"
	"dotnote/internal/platform/search"
)

func filterOriginTerms(notes []domain.Note, terms []search.Term) []domain.Note {
	filtered := make([]domain.Note, 0, len(notes))
	for _, note := range notes {
		matches := true
		for _, term := range terms {
			if term.Field != "repo" && term.Field != "branch" {
				continue
			}
			value := ""
			if note.Origin != nil {
				if term.Field == "repo" {
					value = note.Origin.Project
				} else {
					value = note.Origin.Branch
				}
			}
			found := search.Fold(value) == search.Fold(term.Value)
			if found == term.Negative {
				matches = false
				break
			}
		}
		if matches {
			filtered = append(filtered, note)
		}
	}
	return filtered
}
