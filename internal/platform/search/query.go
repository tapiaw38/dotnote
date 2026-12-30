package search

import (
	"regexp"
	"strings"

	"dotnote/internal/domain"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"
)

var queryPattern = regexp.MustCompile(`(?i)(-?)(?:([a-z]+):)?(?:"([^"]*)"|(\S+))`)

var fields = map[string]bool{"tag": true, "status": true, "book": true, "notebook": true, "title": true, "is": true, "repo": true, "branch": true}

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
		case "repo":
			found = note.Origin != nil && strings.Contains(fold(note.Origin.Project), t.Value)
		case "branch":
			found = note.Origin != nil && strings.Contains(fold(note.Origin.Branch), t.Value)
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
