package wailsadapter

type (
	AddNotebookRequest struct {
		ID       string   `json:"id"`
		Name     string   `json:"name"`
		ParentID *string  `json:"parentId"`
		Icon     *string  `json:"icon,omitempty"`
		Order    *float64 `json:"order,omitempty"`
	}

	RenameNotebookRequest struct {
		NotebookID string `json:"id"`
		Name       string `json:"name"`
	}

	MoveNotebookRequest struct {
		NotebookID string  `json:"id"`
		ParentID   *string `json:"parentId"`
	}

	DeleteNotebookRequest struct {
		NotebookID string `json:"id"`
	}

	SetNotebookIconRequest struct {
		NotebookID string  `json:"id"`
		Icon       *string `json:"icon"`
	}

	ReorderNotebookRequest struct {
		NotebookID string  `json:"id"`
		ParentID   *string `json:"parentId"`
		BeforeID   *string `json:"beforeId"`
		AfterID    *string `json:"afterId"`
	}
)
