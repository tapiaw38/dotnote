package search

import (
	"sort"
	"strings"

	"dotnote/internal/domain"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

var collator = collate.New(language.AmericanEnglish, collate.Numeric)

func CompareManual(a, b domain.Note) int {
	created := func(n domain.Note) float64 {
		if n.CreatedAt != nil {
			return *n.CreatedAt
		}
		return n.UpdatedAt
	}
	switch {
	case a.Order == nil && b.Order == nil:
		if av, bv := created(a), created(b); av != bv {
			if av > bv {
				return -1
			}
			return 1
		}
	case a.Order == nil:
		return -1
	case b.Order == nil:
		return 1
	case *a.Order != *b.Order:
		if *a.Order < *b.Order {
			return -1
		}
		return 1
	}
	return strings.Compare(a.ID, b.ID)
}

func SortNotes(notes []domain.Note, order string) { sortNotes(notes, order) }

func sortNotes(notes []domain.Note, order string) {
	ascending := strings.HasSuffix(order, "-asc")
	sort.SliceStable(notes, func(i, j int) bool { return compare(notes[i], notes[j], order, ascending) < 0 })
}

func compare(a, b domain.Note, order string, ascending bool) int {
	pinned := func(n domain.Note) bool { return n.Pinned != nil && *n.Pinned }
	if pinned(a) != pinned(b) {
		if pinned(a) {
			return -1
		}
		return 1
	}
	if order == "manual" {
		return CompareManual(a, b)
	}
	direction := 1
	if !ascending {
		direction = -1
	}
	if strings.HasPrefix(order, "title-") {
		if c := collator.CompareString(a.Title, b.Title) * direction; c != 0 {
			return c
		}
		if a.UpdatedAt != b.UpdatedAt {
			if a.UpdatedAt > b.UpdatedAt {
				return -1
			}
			return 1
		}
	} else {
		av, bv := a.UpdatedAt, b.UpdatedAt
		if strings.HasPrefix(order, "created-") {
			if a.CreatedAt != nil {
				av = *a.CreatedAt
			}
			if b.CreatedAt != nil {
				bv = *b.CreatedAt
			}
		}
		if av != bv {
			if av < bv {
				return -direction
			}
			return direction
		}
	}
	return strings.Compare(a.ID, b.ID)
}
