package markdown_test

import (
	"context"
	"testing"

	"dotnote/internal/adapters/integrations"
	renderer "dotnote/internal/adapters/markdown"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/markdown"

	"github.com/stretchr/testify/assert"
)

func TestUsecases(t *testing.T) {
	ctx := context.Background()
	usecases := markdown.NewUsecases(appcontext.NewFactory(nil, &integrations.Integrations{Renderer: renderer.New()}, appcontext.Config{}))
	tests := map[string]func(t *testing.T){
		"when rendering": func(t *testing.T) {
			output, err := usecases.Render.Execute(ctx, markdown.RenderInput{Source: "# Title"})
			assert.Nil(t, err)
			assert.Contains(t, output.Data, "<h1")
		},
		"when outlining": func(t *testing.T) {
			output, err := usecases.Outline.Execute(ctx, markdown.OutlineInput{Source: "# Title"})
			assert.Nil(t, err)
			assert.Len(t, output.Data, 1)
		},
		"when no folder is linked": func(t *testing.T) {
			output, err := usecases.RenderNote.Execute(ctx, markdown.RenderNoteInput{NoteID: "n", Source: "![a](x.png)"})
			assert.Nil(t, err)
			assert.NotContains(t, output.Data, "<img")
		},
	}
	for name, test := range tests {
		t.Run(name, test)
	}
}
