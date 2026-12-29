package library

import (
	"dotnote/internal/domain"
)

type (
	TemplateOutputData struct {
		ID                string         `json:"id"`
		Title             string         `json:"title"`
		Body              string         `json:"body"`
		Category          string         `json:"category,omitempty"`
		Status            string         `json:"status,omitempty"`
		Meta              map[string]any `json:"meta,omitempty"`
		AgentInstructions string         `json:"agentInstructions,omitempty"`
	}

	NotebookTemplateBookOutputData struct {
		Key   string   `json:"key,omitempty"`
		Name  string   `json:"name"`
		Icon  string   `json:"icon,omitempty"`
		Order *float64 `json:"order,omitempty"`
	}

	NotebookTemplateNoteOutputData struct {
		Book  string   `json:"book"`
		Title string   `json:"title"`
		Body  string   `json:"body"`
		Tags  []string `json:"tags,omitempty"`
	}

	NotebookTemplateOutputData struct {
		ID          string                           `json:"id"`
		Title       string                           `json:"title"`
		Description string                           `json:"description"`
		Notebook    NotebookTemplateBookOutputData   `json:"notebook"`
		Children    []NotebookTemplateBookOutputData `json:"children"`
		Tags        []string                         `json:"tags"`
		Notes       []NotebookTemplateNoteOutputData `json:"notes"`
	}
)

func toTemplateOutputDataList(templates []domain.Template) []TemplateOutputData {
	data := make([]TemplateOutputData, 0, len(templates))
	for _, template := range templates {
		data = append(data, TemplateOutputData(template))
	}
	return data
}

func toNotebookTemplateOutputData(template domain.NotebookTemplate) NotebookTemplateOutputData {
	children := make([]NotebookTemplateBookOutputData, len(template.Children))
	for i, child := range template.Children {
		children[i] = NotebookTemplateBookOutputData(child)
	}
	notes := make([]NotebookTemplateNoteOutputData, len(template.Notes))
	for i, note := range template.Notes {
		notes[i] = NotebookTemplateNoteOutputData(note)
	}
	return NotebookTemplateOutputData{
		ID:          template.ID,
		Title:       template.Title,
		Description: template.Description,
		Notebook:    NotebookTemplateBookOutputData(template.Notebook),
		Children:    children,
		Tags:        template.Tags,
		Notes:       notes,
	}
}

func toNotebookTemplateOutputDataList(templates []domain.NotebookTemplate) []NotebookTemplateOutputData {
	data := make([]NotebookTemplateOutputData, 0, len(templates))
	for _, template := range templates {
		data = append(data, toNotebookTemplateOutputData(template))
	}
	return data
}
