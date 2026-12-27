package bootstrap

import (
	"testing"

	"dotnote/internal/domain"
	"dotnote/internal/platform/config"
	"dotnote/internal/usecases/agent/bridge"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAgentCustomTemplatesPersistAcrossProfilesAndRemainOptIn(t *testing.T) {
	f := newLinkFixture(t)
	custom := domain.Template{ID: "custom-template", Title: "Private template", Body: "# Outline\n\n<!-- agent -->Guidance<!-- /agent -->\n"}
	require.NoError(t, testLibrary(f.app).SaveTemplate(custom))
	before := f.call("list_templates", nil)["templates"].([]bridge.TemplateOutputData)
	_, err := f.svc.Configure(true, []string{shared}, true, nil, true, true)
	require.NoError(t, err)
	catalog := f.call("list_templates", nil)["templates"].([]bridge.TemplateOutputData)
	require.Len(t, catalog, len(before)+1)
	assert.True(t, catalog[len(catalog)-1].Custom)
	assert.Equal(t, "Guidance", catalog[len(catalog)-1].AgentInstructions)
	created := f.call("create_note", map[string]any{"notebookId": shared, "title": "Draft", "body": custom.Body, "templateId": custom.ID})
	read := f.call("read_note", map[string]any{"noteId": created["id"]})
	assert.NotContains(t, read["body"], "Guidance")
	assert.Equal(t, catalog[len(catalog)-1], read["sourceTemplate"])

	reopened := New(config.Profile{Dir: f.profile})
	defer func() { _ = reopened.Close() }()
	state := reopened.Agents.Get()
	assert.False(t, state.Enabled)
	assert.True(t, state.ShareCustomTemplates)
	loaded, err := testLibrary(reopened).LoadLibrary()
	require.NoError(t, err)
	note := loaded.NoteByID(created["id"].(string))
	require.NotNil(t, note)
	require.NotNil(t, note.SourceTemplateID)
	assert.Equal(t, custom.ID, *note.SourceTemplateID)
}
