package templates

import (
	"time"

	"dotnote/internal/domain"
	"dotnote/internal/platform/utils"

	"github.com/google/uuid"
)

func StarterLibrary() *domain.Library {
	projects, writing, journal := uuid.NewString(), uuid.NewString(), uuid.NewString()
	now := float64(time.Now().UnixMilli())
	return &domain.Library{
		Notebooks: []domain.Notebook{
			{ID: projects, Name: "Projects"},
			{ID: writing, Name: "Writing", ParentID: utils.Pointer(projects)},
			{ID: journal, Name: "Journal"},
		},
		Notes: []domain.Note{
			{
				ID:         uuid.NewString(),
				NotebookID: utils.Pointer(writing),
				Title:      "Welcome to Dotnote",
				Body:       "# Make room for ideas\n\nDotnote is a quiet place for notes. Write Markdown here, then switch between **Edit**, **Preview**, and **Split** above.\n\n- Create a note with `Ctrl+N`\n- Focus search with `Ctrl+F`\n- Toggle split view with `Ctrl+P`\n- Export the open note as Markdown\n\nYour notes stay on this computer.",
				Tags:       []string{"welcome", "guide"},
				Status:     domain.NoteStatusActive,
				UpdatedAt:  now,
			},
			{
				ID:         uuid.NewString(),
				NotebookID: utils.Pointer(projects),
				Title:      "Weekend project",
				Body:       "## A small plan\n\n1. Collect ideas\n2. Pick one\n3. Make a start\n\n> A little progress counts.",
				Tags:       []string{"ideas"},
				Status:     domain.NoteStatusOnHold,
				UpdatedAt:  now - 3600000,
			},
			{
				ID:         uuid.NewString(),
				NotebookID: utils.Pointer(journal),
				Title:      "Today",
				Body:       "## Notes for today\n\nA place to capture passing thoughts.",
				Tags:       []string{"personal"},
				Status:     domain.NoteStatusActive,
				UpdatedAt:  now - 86400000,
			},
		},
	}
}
