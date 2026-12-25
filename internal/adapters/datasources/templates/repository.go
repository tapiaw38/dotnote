package templates

import (
	_ "embed"
	"encoding/json"
	"maps"
	"slices"

	"dotnote/internal/domain"
	"dotnote/internal/platform/utils"
)

//go:generate mockgen -source=repository.go -destination=mocks/repository_mock.go -package=mocks

//go:embed builtin-templates.json
var noteTemplatesJSON []byte

//go:embed builtin-notebook-templates.json
var notebookTemplatesJSON []byte

type (
	Repository interface {
		NoteTemplates() []domain.Template
		NotebookTemplates() []domain.NotebookTemplate
	}

	repository struct{}

	noteTemplateJSON struct {
		ID                string         `json:"id"`
		Title             string         `json:"title"`
		Body              string         `json:"body"`
		Category          string         `json:"category,omitempty"`
		Status            string         `json:"status,omitempty"`
		Meta              map[string]any `json:"meta,omitempty"`
		AgentInstructions string         `json:"agentInstructions,omitempty"`
	}

	notebookTemplateBookJSON struct {
		Key   string   `json:"key,omitempty"`
		Name  string   `json:"name"`
		Icon  string   `json:"icon,omitempty"`
		Order *float64 `json:"order,omitempty"`
	}

	notebookTemplateNoteJSON struct {
		Book  string   `json:"book"`
		Title string   `json:"title"`
		Body  string   `json:"body"`
		Tags  []string `json:"tags,omitempty"`
	}

	notebookTemplateJSON struct {
		ID          string                     `json:"id"`
		Title       string                     `json:"title"`
		Description string                     `json:"description"`
		Notebook    notebookTemplateBookJSON   `json:"notebook"`
		Children    []notebookTemplateBookJSON `json:"children"`
		Tags        []string                   `json:"tags"`
		Notes       []notebookTemplateNoteJSON `json:"notes"`
	}
)

var (
	builtinNoteTemplates     = parseNoteTemplates(noteTemplatesJSON)
	builtinNotebookTemplates = parseNotebookTemplates(notebookTemplatesJSON)
)

func NewRepository() Repository { return &repository{} }

func (*repository) NoteTemplates() []domain.Template { return BuiltinTemplates() }

func (*repository) NotebookTemplates() []domain.NotebookTemplate { return NotebookTemplates() }

func BuiltinTemplates() []domain.Template {
	cloned := make([]domain.Template, len(builtinNoteTemplates))
	for i, item := range builtinNoteTemplates {
		cloned[i] = item.Clone()
	}
	return cloned
}

func NotebookTemplates() []domain.NotebookTemplate {
	cloned := make([]domain.NotebookTemplate, len(builtinNotebookTemplates))
	for i, item := range builtinNotebookTemplates {
		cloned[i] = item.Clone()
	}
	return cloned
}

func parseNoteTemplates(raw []byte) []domain.Template {
	var rows []noteTemplateJSON
	if err := json.Unmarshal(raw, &rows); err != nil {
		panic(err)
	}
	out := make([]domain.Template, len(rows))
	for i, row := range rows {
		out[i] = domain.Template{
			ID:                row.ID,
			Title:             row.Title,
			Body:              row.Body,
			Category:          row.Category,
			Status:            row.Status,
			Meta:              maps.Clone(row.Meta),
			AgentInstructions: row.AgentInstructions,
		}
	}
	return out
}

func parseNotebookTemplates(raw []byte) []domain.NotebookTemplate {
	var rows []notebookTemplateJSON
	if err := json.Unmarshal(raw, &rows); err != nil {
		panic(err)
	}
	out := make([]domain.NotebookTemplate, len(rows))
	for i, row := range rows {
		children := make([]domain.NotebookTemplateBook, len(row.Children))
		for j, child := range row.Children {
			children[j] = domain.NotebookTemplateBook{Key: child.Key, Name: child.Name, Icon: child.Icon, Order: utils.ClonePointer(child.Order)}
		}
		notes := make([]domain.NotebookTemplateNote, len(row.Notes))
		for j, note := range row.Notes {
			notes[j] = domain.NotebookTemplateNote{Book: note.Book, Title: note.Title, Body: note.Body, Tags: slices.Clone(note.Tags)}
		}
		out[i] = domain.NotebookTemplate{
			ID:          row.ID,
			Title:       row.Title,
			Description: row.Description,
			Notebook:    domain.NotebookTemplateBook{Key: row.Notebook.Key, Name: row.Notebook.Name, Icon: row.Notebook.Icon, Order: utils.ClonePointer(row.Notebook.Order)},
			Children:    children,
			Tags:        slices.Clone(row.Tags),
			Notes:       notes,
		}
	}
	return out
}
