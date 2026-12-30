package domain

import (
	"errors"
	"regexp"
	"slices"
	"strings"
)

const (
	RevisionLimit = 20
	MaxNoteBytes  = 4 << 20
)

var ErrNoteSizeLimit = errors.New("note size limit exceeded")

var agentInstructionsBlock = regexp.MustCompile(`(?s)<!--\s*agent\s*-->(.*?)<!--\s*/agent\s*-->`)

type Published struct {
	GistID    string
	URL       string
	UpdatedAt float64
}

type Revision struct {
	Title     string
	Body      string
	UpdatedAt float64
	SavedAt   float64
}

type NoteOrigin struct {
	Client  string
	Project string
	Branch  string
	Commit  string
	At      int64
}

type Note struct {
	ID               string
	NotebookID       *string
	Title            string
	Body             string
	Tags             []string
	Status           NoteStatus
	UpdatedAt        float64
	Pinned           *bool
	SourceTemplateID *string
	CreatedAt        *float64
	DeletedAt        *float64
	AgentUnread      *bool
	Published        *Published
	Order            *float64
	Revisions        []Revision
	ConflictCopy     bool
	Origin           *NoteOrigin
}

func (n *Note) MoveTo(notebookID *string) {
	if !sameOptionalString(n.NotebookID, notebookID) {
		n.ConflictCopy = false
	}
	n.NotebookID = cloneValue(notebookID)
}

func (n *Note) Remember(savedAt float64) {
	revision := Revision{Title: n.Title, Body: n.Body, UpdatedAt: n.UpdatedAt, SavedAt: savedAt}
	n.Revisions = append([]Revision{revision}, n.Revisions...)
	if len(n.Revisions) > RevisionLimit {
		n.Revisions = n.Revisions[:RevisionLimit]
	}
}

func (n Note) Clone() Note {
	clone := n
	clone.NotebookID = cloneValue(n.NotebookID)
	if n.Tags != nil {
		clone.Tags = slices.Clone(n.Tags)
	}
	clone.Revisions = slices.Clone(n.Revisions)
	clone.AgentUnread = cloneValue(n.AgentUnread)
	clone.CreatedAt = cloneValue(n.CreatedAt)
	clone.DeletedAt = cloneValue(n.DeletedAt)
	clone.Pinned = cloneValue(n.Pinned)
	clone.SourceTemplateID = cloneValue(n.SourceTemplateID)
	clone.Order = cloneValue(n.Order)
	clone.Origin = cloneValue(n.Origin)
	if n.Published != nil {
		published := *n.Published
		clone.Published = &published
	}
	return clone
}

func (n Note) Trashed() bool { return n.DeletedAt != nil }

func (n Note) IsPinned() bool { return n.Pinned != nil && *n.Pinned }

func (n Note) WithinSizeLimit() bool { return len(n.Body) <= MaxNoteBytes }

func (n *Note) AppendBody(body string, now float64) error {
	separator := ""
	if body != "" && n.Body != "" && !strings.HasSuffix(n.Body, "\n") {
		separator = "\n"
	}
	if len(n.Body)+len(separator)+len(body) > MaxNoteBytes {
		return ErrNoteSizeLimit
	}
	if body != "" {
		n.Remember(now)
		n.Body += separator + body
		n.UpdatedAt = now
	}
	return nil
}

func (n Note) SameTrackedFields(other Note) bool {
	return n.Title == other.Title &&
		n.Body == other.Body &&
		n.Status == other.Status &&
		sameOptionalString(n.NotebookID, other.NotebookID) &&
		n.IsPinned() == other.IsPinned() &&
		floatOrZero(n.DeletedAt) == floatOrZero(other.DeletedAt) &&
		slices.Equal(n.Tags, other.Tags)
}

func (n Note) SplitAgentInstructions() (string, string) {
	return splitAgentInstructions(n.Body)
}

func splitAgentInstructions(body string) (string, string) {
	matches := agentInstructionsBlock.FindAllStringSubmatchIndex(body, -1)
	if len(matches) == 0 {
		return body, ""
	}
	instructions := make([]string, 0, len(matches))
	for _, m := range matches {
		content := strings.TrimSpace(body[m[2]:m[3]])
		if content != "" {
			instructions = append(instructions, content)
		}
	}
	clean := agentInstructionsBlock.ReplaceAllString(body, "")
	for strings.Contains(clean, "\n\n\n") {
		clean = strings.ReplaceAll(clean, "\n\n\n", "\n\n")
	}
	clean = strings.TrimSpace(clean)
	if body != "" && strings.HasSuffix(body, "\n") && clean != "" {
		clean += "\n"
	}
	return clean, strings.Join(instructions, "\n\n")
}

func sameOptionalString(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func floatOrZero(value *float64) float64 {
	if value == nil {
		return 0
	}
	return *value
}

func cloneValue[T any](value *T) *T {
	if value == nil {
		return nil
	}
	cloned := *value
	return &cloned
}
