package core

import (
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

type NoteLink struct {
	ID     string
	Anchor string
}

type Heading struct {
	ID   string
	Text string
}

type Note struct {
	ID    string
	Title string
}

const space = `\s\x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`

var (
	noteLink = regexp.MustCompile(`(?i)^dotnote:([0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})(?:#([\p{L}\p{N}_-]+))?$`)
	markdown = regexp.MustCompile(`(?i)^\[(?:[^\\\[\]\r\n]|\\[\\\[\]])*\]\((dotnote:[^` + space + `()]+)\)$`)
	escapes  = regexp.MustCompile(`[\\\[\]]`)
	runs     = regexp.MustCompile(`[\r\n]+`)
)

func ParseNoteLink(link string) (NoteLink, bool) {
	decoded, err := url.PathUnescape(link)
	if err != nil || !utf8.ValidString(decoded) {
		return NoteLink{}, false
	}
	m := noteLink.FindStringSubmatch(decoded)
	if m == nil {
		return NoteLink{}, false
	}
	return NoteLink{ID: strings.ToLower(m[1]), Anchor: m[2]}, true
}

func ParseNoteReference(value string) (NoteLink, bool) {
	trimmed := strings.TrimFunc(value, isJSSpace)
	if link, ok := ParseNoteLink(trimmed); ok {
		return link, true
	}
	if m := markdown.FindStringSubmatch(trimmed); m != nil {
		return ParseNoteLink(m[1])
	}
	return NoteLink{}, false
}

func NoteLinkText(note Note, heading *Heading) string {
	title := note.Title
	if title == "" {
		title = "Untitled note"
	}
	label := title
	target := "dotnote:" + note.ID
	if heading != nil {
		label += " › " + heading.Text
		target += "#" + heading.ID
	}
	label = escapes.ReplaceAllString(runs.ReplaceAllString(label, " "), `\$0`)
	return "[" + label + "](" + target + ")"
}

type Fragment struct {
	Anchor   string `json:"anchor"`
	Kind     string `json:"kind"`
	FromLine int    `json:"fromLine"`
	ToLine   int    `json:"toLine"`
	Text     string `json:"text"`
}

var lineAnchor = regexp.MustCompile(`(?i)^L(\d+)(?:-L(\d+))?$`)

type Section struct {
	ID    string
	Line  int
	Level int
}

func ResolveFragment(body, anchor string, headings []Section) (Fragment, error) {
	if anchor == "" {
		return Fragment{}, nil
	}
	lines := strings.Split(body, "\n")
	if m := lineAnchor.FindStringSubmatch(anchor); m != nil {
		from, _ := strconv.Atoi(m[1])
		to := from
		if m[2] != "" {
			to, _ = strconv.Atoi(m[2])
		}
		if from < 1 || to < from || to > len(lines) {
			return Fragment{}, apperrors.NewApplicationError(mappings.AgentLineRangeNotFoundError, nil)
		}
		return Fragment{Anchor: anchor, Kind: "lines", FromLine: from, ToLine: to, Text: strings.Join(lines[from-1:to], "\n")}, nil
	}
	for i, h := range headings {
		if !strings.EqualFold(h.ID, anchor) || h.Line < 1 || h.Line > len(lines) {
			continue
		}
		start, end := h.Line-1, len(lines)
		for _, next := range headings[i+1:] {
			if next.Level <= h.Level {
				end = next.Line - 1
				break
			}
		}
		for end > start+1 && strings.TrimSpace(lines[end-1]) == "" {
			end--
		}
		return Fragment{Anchor: anchor, Kind: "heading", FromLine: h.Line, ToLine: end, Text: strings.Join(lines[start:end], "\n")}, nil
	}
	return Fragment{}, apperrors.NewApplicationError(mappings.AgentHeadingNotFoundError, nil)
}
