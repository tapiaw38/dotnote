package domain

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
)

var (
	templateInstructionStart = regexp.MustCompile(`^>\s*#\s*!`)
	templateDatePattern      = regexp.MustCompile(`\{\{\s*'now'\s*\|\s*date:\s*'([^']*)'\s*\}\}`)
)

type (
	Template struct {
		ID                string
		Title             string
		Body              string
		Category          string
		Status            string
		Meta              map[string]any
		AgentInstructions string
	}

	TemplateOptions struct {
		Notebooks        []Notebook
		FallbackNotebook *string
		DefaultNotebook  *string
		Tag              string
		Status           string
		Now              time.Time
	}

	TemplateDraft struct {
		Title      string
		Body       string
		Tags       []string
		NotebookID *string
		Status     NoteStatus
	}

	NotebookTemplateBook struct {
		Key   string
		Name  string
		Icon  string
		Order *float64
	}

	NotebookTemplateNote struct {
		Book  string
		Title string
		Body  string
		Tags  []string
	}

	NotebookTemplate struct {
		ID          string
		Title       string
		Description string
		Notebook    NotebookTemplateBook
		Children    []NotebookTemplateBook
		Tags        []string
		Notes       []NotebookTemplateNote
	}
)

func (t Template) Clone() Template {
	clone := t
	clone.Meta = maps.Clone(t.Meta)
	return clone
}

func (t Template) SplitAgentInstructions() (string, string) {
	body, embedded := splitAgentInstructions(t.Body)
	explicit := strings.TrimSpace(t.AgentInstructions)
	switch {
	case explicit == "" || explicit == embedded:
		return body, embedded
	case embedded == "":
		return body, explicit
	default:
		return body, strings.Join([]string{explicit, embedded}, "\n\n")
	}
}

func (t Template) EditedFrom(previous Template) Template {
	if t.Category == "" {
		t.Category = previous.Category
	}
	if t.Status == "" {
		t.Status = previous.Status
	}
	if t.Meta == nil {
		t.Meta = maps.Clone(previous.Meta)
	}
	_, kept := previous.SplitAgentInstructions()
	if t.AgentInstructions != "" || kept == "" {
		return t
	}
	body, added := splitAgentInstructions(t.Body)
	if added != "" && !strings.Contains("\n\n"+kept+"\n\n", "\n\n"+added+"\n\n") {
		kept += "\n\n" + added
	}
	t.Body, t.AgentInstructions = body, kept
	return t
}

func (t Template) RenderTitle(now time.Time) string {
	if title, ok := t.Meta["title"].(string); ok && title != "" {
		return renderTemplateTitle(title, now)
	}
	return t.Title
}

func (t Template) Draft(options TemplateOptions) TemplateDraft {
	body, _ := t.SplitAgentInstructions()
	draft := TemplateDraft{
		Title:      t.RenderTitle(options.Now),
		Body:       stripTemplateInstructions(body),
		Tags:       t.metaTags(),
		NotebookID: t.metaNotebook(options),
		Status:     NoteStatus(options.Status),
	}
	if draft.Status == "" {
		draft.Status = NoteStatusActive
	}
	if status, ok := t.Meta["status"].(string); ok && strings.TrimSpace(status) != "" {
		draft.Status = NoteStatus(status)
	}
	if len(draft.Tags) == 0 && options.Tag != "" {
		draft.Tags = []string{options.Tag}
	}
	return draft
}

func (t Template) metaTags() []string {
	values, ok := t.Meta["tags"].([]any)
	if !ok || len(values) == 0 {
		return []string{}
	}
	tags := make([]string, 0, len(values))
	for _, value := range values {
		if tag, ok := value.(string); ok && strings.TrimSpace(tag) != "" {
			tags = append(tags, strings.TrimSpace(tag))
		}
	}
	return tags
}

func (t Template) metaNotebook(options TemplateOptions) *string {
	wanted, ok := t.Meta["notebook"].(string)
	if !ok || wanted == "" {
		return options.FallbackNotebook
	}
	for _, book := range options.Notebooks {
		if book.Name == wanted || book.ID == wanted {
			id := book.ID
			return &id
		}
	}
	if options.FallbackNotebook == nil {
		return options.DefaultNotebook
	}
	return options.FallbackNotebook
}

func (t NotebookTemplate) Clone() NotebookTemplate {
	children := make([]NotebookTemplateBook, len(t.Children))
	for i, child := range t.Children {
		children[i] = NotebookTemplateBook{Key: child.Key, Name: child.Name, Icon: child.Icon, Order: cloneValue(child.Order)}
	}
	notes := make([]NotebookTemplateNote, len(t.Notes))
	for i, note := range t.Notes {
		notes[i] = NotebookTemplateNote{Book: note.Book, Title: note.Title, Body: note.Body, Tags: slices.Clone(note.Tags)}
	}
	return NotebookTemplate{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Notebook:    NotebookTemplateBook{Key: t.Notebook.Key, Name: t.Notebook.Name, Icon: t.Notebook.Icon, Order: cloneValue(t.Notebook.Order)},
		Children:    children,
		Tags:        slices.Clone(t.Tags),
		Notes:       notes,
	}
}

func (t NotebookTemplate) Instantiate(now float64, newID func() string) ([]Notebook, []Note) {
	books, ids := t.notebooks(newID)
	notes := make([]Note, 0, len(t.Notes))
	for _, spec := range t.Notes {
		bookID, ok := ids[spec.Book]
		if !ok {
			bookID = books[0].ID
		}
		tags := append([]string{}, spec.Tags...)
		if len(tags) == 0 {
			tags = append(tags, t.Tags...)
		}
		createdAt := now
		notes = append(notes, Note{
			ID:         newID(),
			NotebookID: &bookID,
			Title:      trimmedOr(spec.Title, "Untitled note"),
			Body:       spec.Body,
			Tags:       tags,
			Status:     NoteStatusActive,
			CreatedAt:  &createdAt,
			UpdatedAt:  now,
		})
	}
	return books, notes
}

func (t NotebookTemplate) notebooks(newID func() string) ([]Notebook, map[string]string) {
	root := notebookFromSpec(t.Notebook, t.Title, nil, newID)
	books := []Notebook{root}
	ids := map[string]string{"": root.ID}
	for i, spec := range t.Children {
		rootID := root.ID
		child := notebookFromSpec(spec, "Notebook", &rootID, newID)
		if child.Order == nil {
			order := float64(i + 1)
			child.Order = &order
		}
		key := spec.Key
		if key == "" {
			key = spec.Name
		}
		ids[key] = child.ID
		books = append(books, child)
	}
	return books, ids
}

func notebookFromSpec(spec NotebookTemplateBook, fallbackName string, parentID *string, newID func() string) Notebook {
	book := Notebook{ID: newID(), Name: trimmedOr(spec.Name, fallbackName), ParentID: parentID, Order: cloneValue(spec.Order)}
	if icon := strings.TrimSpace(spec.Icon); icon != "" {
		book.Icon = &icon
	}
	return book
}

func trimmedOr(value, fallback string) string {
	if trimmed := strings.TrimSpace(value); trimmed != "" {
		return trimmed
	}
	return fallback
}

func stripTemplateInstructions(body string) string {
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	kept := make([]string, 0, len(lines))
	inside := false
	for _, line := range lines {
		if templateInstructionStart.MatchString(line) {
			inside = true
			continue
		}
		if inside && strings.HasPrefix(line, ">") {
			continue
		}
		inside = false
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

func renderTemplateTitle(pattern string, now time.Time) string {
	return templateDatePattern.ReplaceAllStringFunc(pattern, func(match string) string {
		capture := templateDatePattern.FindStringSubmatch(match)
		if len(capture) < 2 {
			return match
		}
		replacer := strings.NewReplacer(
			"%Y", now.Format("2006"), "%y", now.Format("06"), "%m", now.Format("01"), "%d", now.Format("02"),
			"%H", now.Format("15"), "%M", now.Format("04"), "%S", now.Format("05"),
			"%A", now.Format("Monday"), "%a", "Sun", "%B", now.Format("January"), "%b", "Jan",
		)
		return replacer.Replace(capture[1])
	})
}
