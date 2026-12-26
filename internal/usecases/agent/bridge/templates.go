package bridge

import (
	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/domain"
)

type TemplateOutputData struct {
	ID                string         `json:"id"`
	Title             string         `json:"title"`
	Body              string         `json:"body"`
	Category          string         `json:"category,omitempty"`
	Status            string         `json:"status,omitempty"`
	Meta              map[string]any `json:"meta,omitempty"`
	AgentInstructions string         `json:"agentInstructions,omitempty"`
}

func toTemplateOutputData(t domain.Template) TemplateOutputData {
	body, instructions := t.SplitAgentInstructions()
	return TemplateOutputData{
		ID:                t.ID,
		Title:             t.Title,
		Body:              body,
		Category:          t.Category,
		Status:            t.Status,
		Meta:              t.Meta,
		AgentInstructions: instructions,
	}
}

func builtinTemplates() []domain.Template { return templates.BuiltinTemplates() }

func isBuiltin(id string) bool {
	for _, t := range builtinTemplates() {
		if t.ID == id {
			return true
		}
	}
	return false
}
