package library_test

import (
	"context"
	"path/filepath"
	"testing"

	"dotnote/internal/adapters/datasources/repositories"
	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/library"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEditingATemplateKeepsItsAgentInstructions(t *testing.T) {
	cases := map[string]struct {
		stored   domain.Template
		edited   string
		body     string
		guidance string
	}{
		"separate field": {
			stored: domain.Template{ID: "t", Title: "Old", Body: "# Outline", AgentInstructions: "keep me", Category: "Work", Status: "On hold", Meta: map[string]any{"tags": []any{"x"}}},
			edited: "# Changed", body: "# Changed", guidance: "keep me",
		},
		"block inside the body": {
			stored: domain.Template{ID: "t", Title: "Old", Body: "# Outline\n\n<!-- agent -->from the body<!-- /agent -->\n"},
			edited: "# Changed\n", body: "# Changed\n", guidance: "from the body",
		},
		"field and block": {
			stored: domain.Template{ID: "t", Title: "Old", Body: "# Outline\n\n<!-- agent -->second<!-- /agent -->\n", AgentInstructions: "first"},
			edited: "# Changed\n", body: "# Changed\n", guidance: "first\n\nsecond",
		},
		"the same block typed again": {
			stored: domain.Template{ID: "t", Title: "Old", Body: "# Outline", AgentInstructions: "keep me"},
			edited: "# Changed\n\n<!-- agent -->keep me<!-- /agent -->\n", body: "# Changed\n", guidance: "keep me",
		},
		"a new block is added": {
			stored: domain.Template{ID: "t", Title: "Old", Body: "# Outline", AgentInstructions: "first"},
			edited: "# Changed\n\n<!-- agent -->extra<!-- /agent -->\n", body: "# Changed\n", guidance: "first\n\nextra",
		},
		"no instructions": {
			stored: domain.Template{ID: "t", Title: "Old", Body: "# Outline"},
			edited: "# Changed", body: "# Changed",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			repo, err := libraryRepo.OpenRepository(context.Background(), dir, filepath.Join(dir, "notes.json"))
			require.NoError(t, err)
			defer repo.Close()
			require.NoError(t, repo.Initialize(context.Background(), &domain.Library{Notebooks: []domain.Notebook{}, Notes: []domain.Note{}, Templates: []domain.Template{tc.stored}}))
			factory := appcontext.NewFactory(&repositories.Repositories{Library: repo}, &integrations.Integrations{}, appcontext.Config{})
			save := library.NewSaveTemplateUsecase(factory)
			stored := func() domain.Template {
				lib, loadErr := repo.GetLibrary(context.Background())
				require.NoError(t, loadErr)
				require.Len(t, lib.Templates, 1)
				return lib.Templates[0]
			}
			edited := tc.edited

			for _, title := range []string{"Renamed", "Renamed again", "Renamed twice"} {
				_, saveErr := save.Execute(context.Background(), library.SaveTemplateInput{Template: library.TemplateFields{ID: "t", Title: title, Body: edited}})
				require.Nil(t, saveErr)
				body, guidance := stored().SplitAgentInstructions()
				assert.Equal(t, tc.body, body)
				assert.Equal(t, tc.guidance, guidance)
				edited = body
			}

			after := stored()
			assert.Equal(t, "Renamed twice", after.Title)
			assert.Equal(t, tc.stored.Category, after.Category)
			assert.Equal(t, tc.stored.Status, after.Status)
			assert.Equal(t, tc.stored.Meta, after.Meta)
		})
	}
}
