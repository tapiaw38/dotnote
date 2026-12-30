package libraryformat

type (
	DayActivityJSON struct {
		Created int `json:"created"`
		Edited  int `json:"edited"`
	}

	PublishedJSON struct {
		GistID    string  `json:"gistId"`
		URL       string  `json:"url"`
		UpdatedAt float64 `json:"updatedAt"`
	}

	NotebookJSON struct {
		ID       string   `json:"id"`
		Name     string   `json:"name"`
		ParentID *string  `json:"parentId"`
		Icon     *string  `json:"icon,omitempty"`
		Order    *float64 `json:"order,omitempty"`
	}

	NoteOriginJSON struct {
		Client  string `json:"client"`
		Project string `json:"project"`
		Branch  string `json:"branch"`
		Commit  string `json:"commit"`
		At      int64  `json:"at"`
	}

	RevisionJSON struct {
		Title     string  `json:"title"`
		Body      string  `json:"body"`
		UpdatedAt float64 `json:"updatedAt"`
		SavedAt   float64 `json:"savedAt"`
	}

	NoteJSON struct {
		ID               string          `json:"id"`
		NotebookID       *string         `json:"notebookId"`
		Title            string          `json:"title"`
		Body             string          `json:"body"`
		Tags             []string        `json:"tags"`
		Status           string          `json:"status"`
		UpdatedAt        float64         `json:"updatedAt"`
		Pinned           *bool           `json:"pinned,omitempty"`
		SourceTemplateID *string         `json:"sourceTemplateId,omitempty"`
		CreatedAt        *float64        `json:"createdAt,omitempty"`
		DeletedAt        *float64        `json:"deletedAt,omitempty"`
		AgentUnread      *bool           `json:"agentUnread,omitempty"`
		Published        *PublishedJSON  `json:"published,omitempty"`
		Order            *float64        `json:"order,omitempty"`
		Revisions        []RevisionJSON  `json:"revisions,omitempty"`
		ConflictCopy     bool            `json:"conflictCopy,omitempty"`
		Origin           *NoteOriginJSON `json:"origin,omitempty"`
	}

	TemplateJSON struct {
		ID                string         `json:"id"`
		Title             string         `json:"title"`
		Body              string         `json:"body"`
		Category          string         `json:"category,omitempty"`
		Status            string         `json:"status,omitempty"`
		Meta              map[string]any `json:"meta,omitempty"`
		AgentInstructions string         `json:"agentInstructions,omitempty"`
	}

	libraryEncoded struct {
		Notebooks   []NotebookJSON             `json:"notebooks"`
		Notes       []NoteJSON                 `json:"notes"`
		Templates   *[]TemplateJSON            `json:"templates,omitempty"`
		Activity    map[string]DayActivityJSON `json:"activity,omitempty"`
		ActivityDay string                     `json:"activityDay,omitempty"`
		ActivityIDs []string                   `json:"activityIds,omitempty"`
	}

	libraryDecoded struct {
		Notebooks   []NotebookJSON             `json:"notebooks"`
		Notes       []NoteJSON                 `json:"notes"`
		Templates   []TemplateJSON             `json:"templates,omitempty"`
		Activity    map[string]DayActivityJSON `json:"activity,omitempty"`
		ActivityDay string                     `json:"activityDay,omitempty"`
		ActivityIDs []string                   `json:"activityIds,omitempty"`
	}
)
