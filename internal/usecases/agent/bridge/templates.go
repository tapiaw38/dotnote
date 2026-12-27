package bridge

import (
	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/domain"
)

type templateEntry struct {
	template domain.Template
	custom   bool
}

type TemplateOutputData struct {
	ID                string         `json:"id"`
	Title             string         `json:"title"`
	Body              string         `json:"body"`
	Category          string         `json:"category,omitempty"`
	Status            string         `json:"status,omitempty"`
	Meta              map[string]any `json:"meta,omitempty"`
	AgentInstructions string         `json:"agentInstructions,omitempty"`
	Custom            bool           `json:"custom,omitempty"`
}

func toTemplateOutputData(entry templateEntry) TemplateOutputData {
	t := entry.template
	body, instructions := t.SplitAgentInstructions()
	return TemplateOutputData{
		ID:                t.ID,
		Title:             t.Title,
		Body:              body,
		Category:          t.Category,
		Status:            t.Status,
		Meta:              t.Meta,
		AgentInstructions: instructions,
		Custom:            entry.custom,
	}
}

func builtinTemplates() []domain.Template { return templates.BuiltinTemplates() }

func (s *Service) templateCatalogLocked(lib *domain.Library) []templateEntry {
	builtins := builtinTemplates()
	catalog := make([]templateEntry, 0, len(builtins))
	seen := map[string]bool{}
	for _, template := range builtins {
		catalog = append(catalog, templateEntry{template: template})
		seen[template.ID] = true
	}
	if s.settingsValue.ShareCustomTemplates && lib != nil {
		for _, template := range lib.Templates {
			if seen[template.ID] {
				continue
			}
			catalog = append(catalog, templateEntry{template: template, custom: true})
			seen[template.ID] = true
		}
	}
	return catalog
}

func (s *Service) templateByIDLocked(lib *domain.Library, id string) (templateEntry, bool) {
	for _, entry := range s.templateCatalogLocked(lib) {
		if entry.template.ID == id {
			return entry, true
		}
	}
	return templateEntry{}, false
}
