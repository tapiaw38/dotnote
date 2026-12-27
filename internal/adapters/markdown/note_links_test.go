package markdown

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNoteLinks(t *testing.T) {
	const id = "0a1b2c3d-1111-4222-8333-444455556666"
	link := "[A](dotnote:" + id + ")"
	one := func(line int, text string) []NoteLink { return []NoteLink{{TargetID: id, Line: line, Text: text}} }
	cases := map[string]struct {
		source string
		want   []NoteLink
	}{
		"plain link":          {"Intro\n\nSee " + link + " now.", one(3, "See "+link+" now.")},
		"section fragment":    {"[A](dotnote:" + id + "#setup)", one(1, "[A](dotnote:"+id+"#setup)")},
		"line fragment":       {"[A](dotnote:" + id + "#L3-L9)", one(1, "[A](dotnote:"+id+"#L3-L9)")},
		"uppercase id":        {"[A](DOTNOTE:" + strings.ToUpper(id) + ")", one(1, "[A](DOTNOTE:"+strings.ToUpper(id)+")")},
		"reference link":      {"- item\n- [A][r]\n\n[r]: dotnote:" + id, one(2, "- [A][r]")},
		"inside a table":      {"| a |\n|---|\n| " + link + " |", one(3, "| "+link+" |")},
		"in a quote":          {"> quoted\n> " + link, one(2, "> "+link)},
		"empty label":         {"x\n[](dotnote:" + id + ")", one(2, "[](dotnote:"+id+")")},
		"windows newlines":    {"a\r\nb " + link, one(2, "b "+link)},
		"code span":           {"`" + link + "`", []NoteLink{}},
		"fenced code":         {"```\n" + link + "\n```", []NoteLink{}},
		"indented code":       {"    " + link, []NoteLink{}},
		"block comment":       {"<!--\n" + link + "\n-->", []NoteLink{}},
		"inline comment":      {"text <!-- " + link + " --> end", []NoteLink{}},
		"autolink":            {"<dotnote:" + id + ">", []NoteLink{}},
		"bare address":        {"dotnote:" + id, []NoteLink{}},
		"image":               {"![x](dotnote:" + id + ")", []NoteLink{}},
		"invalid destination": {"[A](dotnote:nope)", []NoteLink{}},
		"two links":           {link + "\n\n" + link, append(one(1, link), one(3, link)...)},
	}
	adapter := New()
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, adapter.NoteLinks(tc.source))
		})
	}
}

func TestNoteLinksBoundsLongLines(t *testing.T) {
	source := strings.Repeat("á", 500) + " [A](dotnote:0a1b2c3d-1111-4222-8333-444455556666) " + strings.Repeat("é", 500)

	links := New().NoteLinks(source)

	assert.Len(t, links, 1)
	assert.Contains(t, links[0].Text, "[A](dotnote:")
	assert.LessOrEqual(t, len([]rune(links[0].Text)), 252)
}
