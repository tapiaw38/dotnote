package search

import (
	"regexp"
	"sort"
	"strings"

	"dotnote/internal/domain"

	"golang.org/x/text/cases"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"
)

type Options struct {
	NotebookID *string `json:"notebookId"`
	Search     string  `json:"search"`
	Tag        string  `json:"tag"`
	Status     string  `json:"status"`
	PinnedOnly bool    `json:"pinnedOnly"`
	Order      string  `json:"order"`
}

var queryPattern = regexp.MustCompile(`(?i)(-?)(?:([a-z]+):)?(?:"([^"]*)"|(\S+))`)
var fields = map[string]bool{"tag": true, "status": true, "book": true, "notebook": true, "title": true, "is": true}
var collator = collate.New(language.AmericanEnglish, collate.Numeric)
var foldCase = cases.Lower(language.AmericanEnglish)

type Term struct {
	Negative     bool
	Field, Value string
}

func Fold(value string) string { return fold(value) }
func fold(value string) string { return foldCase.String(norm.NFKC.String(value)) }

func CompileQuery(query string) []Term {
	matches := queryPattern.FindAllStringSubmatch(query, -1)
	terms := make([]Term, 0, len(matches))
	for _, match := range matches {
		negative, field, quoted, plain := match[1], strings.ToLower(match[2]), match[3], match[4]
		value := quoted
		if value == "" && plain != "" {
			value = plain
		}
		if field != "" && !fields[field] {
			value = field + ":" + value
			field = ""
		}
		value = fold(value)
		if value != "" {
			terms = append(terms, Term{Negative: negative == "-", Field: field, Value: value})
		}
	}
	return terms
}
func compile(query string) []Term { return CompileQuery(query) }

func VisibleNotes(data *domain.Library, options Options) []domain.Note {
	if data == nil {
		return nil
	}
	order := options.Order
	if order == "" {
		order = "updated-desc"
	}
	bookNames := make(map[string]string, len(data.Notebooks))
	children := make(map[string][]string)
	for _, book := range data.Notebooks {
		bookNames[book.ID] = fold(book.Name)
		parent := ""
		if book.ParentID != nil {
			parent = *book.ParentID
		}
		children[parent] = append(children[parent], book.ID)
	}
	scope := map[string]bool{}
	if options.NotebookID != nil && *options.NotebookID != "" {
		pending := []string{*options.NotebookID}
		for len(pending) > 0 {
			id := pending[len(pending)-1]
			pending = pending[:len(pending)-1]
			if scope[id] {
				continue
			}
			scope[id] = true
			pending = append(pending, children[id]...)
		}
	}
	terms := compile(options.Search)
	tag := options.Tag
	status := options.Status
	result := make([]domain.Note, 0, len(data.Notes))
	for _, note := range data.Notes {
		if note.DeletedAt != nil || options.PinnedOnly && (note.Pinned == nil || !*note.Pinned) {
			continue
		}
		if options.NotebookID != nil && *options.NotebookID != "" && (note.NotebookID == nil || !scope[*note.NotebookID]) {
			continue
		}
		if tag != "" {
			found := false
			for _, value := range note.Tags {
				if value == tag {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		if status != "" && string(note.Status) != status {
			continue
		}
		if !matches(note, terms, bookNames) {
			continue
		}
		result = append(result, note)
	}
	sortNotes(result, order)
	return result
}

func matches(note domain.Note, terms []Term, books map[string]string) bool {
	title, body := fold(note.Title), fold(note.Body)
	tags := make([]string, len(note.Tags))
	for i, v := range note.Tags {
		tags[i] = fold(v)
	}
	for _, t := range terms {
		found := false
		switch t.Field {
		case "tag":
			for _, v := range tags {
				if v == t.Value {
					found = true
					break
				}
			}
		case "status":
			found = fold(string(note.Status)) == t.Value
		case "book", "notebook":
			if note.NotebookID != nil {
				found = books[*note.NotebookID] == t.Value
			}
		case "title":
			found = strings.Contains(title, t.Value)
		case "is":
			switch t.Value {
			case "pinned":
				found = note.Pinned != nil && *note.Pinned
			case "unread":
				found = note.AgentUnread != nil && *note.AgentUnread
			}
		default:
			found = strings.Contains(title, t.Value) || strings.Contains(body, t.Value)
			if !found {
				for _, v := range tags {
					if strings.Contains(v, t.Value) {
						found = true
						break
					}
				}
			}
		}
		if t.Negative == found {
			return false
		}
	}
	return true
}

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
