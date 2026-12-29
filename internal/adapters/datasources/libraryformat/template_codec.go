package libraryformat

import (
	"encoding/json"
	"maps"

	"dotnote/internal/domain"
)

func ToTemplateJSON(tmpl domain.Template) TemplateJSON {
	return TemplateJSON{
		ID:                tmpl.ID,
		Title:             tmpl.Title,
		Body:              tmpl.Body,
		Category:          tmpl.Category,
		Status:            tmpl.Status,
		Meta:              maps.Clone(tmpl.Meta),
		AgentInstructions: tmpl.AgentInstructions,
	}
}

func FromTemplateJSON(tmpl TemplateJSON) domain.Template {
	return domain.Template{
		ID:                tmpl.ID,
		Title:             tmpl.Title,
		Body:              tmpl.Body,
		Category:          tmpl.Category,
		Status:            tmpl.Status,
		Meta:              maps.Clone(tmpl.Meta),
		AgentInstructions: tmpl.AgentInstructions,
	}
}

func MarshalTemplate(tmpl domain.Template) ([]byte, error) {
	return json.Marshal(ToTemplateJSON(tmpl))
}

func UnmarshalTemplate(data []byte, target *domain.Template) error {
	var raw TemplateJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*target = FromTemplateJSON(raw)
	return nil
}
