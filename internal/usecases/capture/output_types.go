package capture

import "dotnote/internal/usecases/library"

type (
	QuickNoteOutputData struct {
		ID         string  `json:"id,omitempty"`
		Title      string  `json:"title,omitempty"`
		NotebookID *string `json:"notebookId,omitempty"`
		Discarded  bool    `json:"discarded"`
		Created    bool    `json:"created"`
	}

	ContextOutputData struct {
		NotebookID *string `json:"notebookId"`
	}

	SavedNoteOutputData struct {
		QuickNoteOutputData
		Note library.NoteOutputData `json:"-"`
	}
)
