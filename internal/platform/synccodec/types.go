package synccodec

import "encoding/json"

const Format = 1

const (
	KindNote     = "note"
	KindNotebook = "notebook"
	KindTemplate = "template"
)

type envelope struct {
	Format int             `json:"format"`
	Kind   string          `json:"kind"`
	ID     string          `json:"id"`
	Data   json.RawMessage `json:"data"`
}

type noteData struct {
	NotebookID       *string        `json:"notebook_id"`
	Title            string         `json:"title"`
	Body             string         `json:"body"`
	Tags             []string       `json:"tags"`
	Status           string         `json:"status"`
	UpdatedAt        float64        `json:"updated_at"`
	Pinned           *bool          `json:"pinned"`
	SourceTemplateID *string        `json:"source_template_id"`
	CreatedAt        *float64       `json:"created_at"`
	DeletedAt        *float64       `json:"deleted_at"`
	Published        *publishedData `json:"published"`
	Order            *float64       `json:"order"`
	ConflictCopy     bool           `json:"conflict_copy"`
	Origin           *originData    `json:"origin"`
}

type publishedData struct {
	GistID    string  `json:"gist_id"`
	URL       string  `json:"url"`
	UpdatedAt float64 `json:"updated_at"`
}

type originData struct {
	Client  string `json:"client"`
	Project string `json:"project"`
	Branch  string `json:"branch"`
	Commit  string `json:"commit"`
	At      int64  `json:"at"`
}

type notebookData struct {
	Name     string   `json:"name"`
	ParentID *string  `json:"parent_id"`
	Icon     *string  `json:"icon"`
	Order    *float64 `json:"order"`
}

type templateData struct {
	Title             string         `json:"title"`
	Body              string         `json:"body"`
	Category          string         `json:"category"`
	Status            string         `json:"status"`
	Meta              map[string]any `json:"meta"`
	AgentInstructions string         `json:"agent_instructions"`
}
