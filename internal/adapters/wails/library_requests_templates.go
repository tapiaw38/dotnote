package wailsadapter

type (
	SaveTemplateRequest struct {
		ID                string         `json:"id"`
		Title             string         `json:"title"`
		Body              string         `json:"body"`
		Category          string         `json:"category,omitempty"`
		Status            string         `json:"status,omitempty"`
		Meta              map[string]any `json:"meta,omitempty"`
		AgentInstructions string         `json:"agentInstructions,omitempty"`
	}

	CreateNotebookFromTemplateRequest struct {
		TemplateID string `json:"templateId"`
	}

	DeleteTemplateRequest struct {
		TemplateID string `json:"id"`
	}
)
