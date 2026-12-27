package bridge

import (
	"encoding/json"
	"strings"
	"testing"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCustomTemplateSharingControlsCatalogCreationAndSource(t *testing.T) {
	customID := "custom-template-secret"
	f := newAgentFixture(t, domain.Note{ID: "existing", Title: "Existing", Body: "Shared note content", Status: "Active", SourceTemplateID: &customID})
	f.lib.data.Templates = []domain.Template{{ID: customID, Title: "Private template", Body: "# Outline\n\n<!-- agent -->embedded guidance<!-- /agent -->\n", AgentInstructions: "separate guidance"}}
	f.connect()
	request := map[string]any{"notebookId": "shared", "title": "New", "body": "# Outline\n\n<!-- agent -->embedded guidance<!-- /agent -->\n", "templateId": customID}

	without := f.call("list_templates", nil)["templates"].([]TemplateOutputData)
	encoded, err := json.Marshal(without)
	require.NoError(t, err)
	assert.NotContains(t, string(encoded), customID)
	assert.NotContains(t, string(encoded), "Private template")
	assert.NotContains(t, f.call("read_note", map[string]any{"noteId": "existing"}), "sourceTemplate")
	for _, tool := range []string{"create_note", "propose_create_note"} {
		f.configure(true, true)
		_, err = f.svc.Dispatch(f.session, tool, request)
		require.ErrorContains(t, err, "Unknown template")
	}

	restore := true
	_, err = f.svc.Configure(true, []string{"shared", "second"}, true, &restore, true, true)
	require.NoError(t, err)
	assert.True(t, f.svc.Get().ShareCustomTemplates)
	assert.True(t, f.settings.value.ShareCustomTemplates)
	with := f.call("list_templates", nil)["templates"].([]TemplateOutputData)
	require.Len(t, with, len(without)+1)
	entry := with[len(with)-1]
	assert.Equal(t, customID, entry.ID)
	assert.True(t, entry.Custom)
	assert.Equal(t, "# Outline\n", entry.Body)
	assert.Equal(t, "separate guidance\n\nembedded guidance", entry.AgentInstructions)
	assert.NotContains(t, entry.Body, "guidance")
	source := f.call("read_note", map[string]any{"noteId": "existing"})["sourceTemplate"]
	assert.Equal(t, entry, source)

	direct := f.call("create_note", request)
	note := f.lib.data.NoteByID(direct["id"].(string))
	require.NotNil(t, note)
	require.NotNil(t, note.SourceTemplateID)
	assert.Equal(t, customID, *note.SourceTemplateID)
	assert.NotContains(t, note.Body, "embedded guidance")
	assert.Equal(t, entry, f.call("read_note", map[string]any{"noteId": note.ID})["sourceTemplate"])

	queued := f.call("propose_create_note", request)
	proposalID := queued["proposalId"].(string)
	proposal, err := f.svc.Review(proposalID)
	require.NoError(t, err)
	assert.NotContains(t, proposal.After, "embedded guidance")
	saved, err := f.svc.Accept(proposalID)
	require.NoError(t, err)
	require.NotNil(t, saved.SourceTemplateID)
	assert.Equal(t, customID, *saved.SourceTemplateID)
	assert.NotContains(t, saved.Body, "guidance")

	_, err = f.svc.Configure(true, []string{"shared", "second"}, true, &restore, true, false)
	require.NoError(t, err)
	assert.Equal(t, without, f.call("list_templates", nil)["templates"])
	assert.NotContains(t, f.call("read_note", map[string]any{"noteId": note.ID}), "sourceTemplate")
	_, err = f.svc.Dispatch(f.session, "create_note", request)
	require.ErrorContains(t, err, "Unknown template")
}

func TestCustomTemplatePermissionRecheckedWhenAccepting(t *testing.T) {
	for name, revoke := range map[string]func(*agentFixture){
		"sharing disabled": func(f *agentFixture) {
			_, err := f.svc.Configure(true, []string{"shared", "second"}, true, nil, true, false)
			require.NoError(f.t, err)
		},
		"template removed": func(f *agentFixture) { f.lib.data.Templates = nil },
	} {
		t.Run(name, func(t *testing.T) {
			f := newAgentFixture(t)
			f.lib.data.Templates = []domain.Template{{ID: "custom", Title: "Custom", Body: "body"}}
			_, err := f.svc.Configure(true, []string{"shared", "second"}, true, nil, true, true)
			require.NoError(t, err)
			f.connect()
			queued := f.call("propose_create_note", map[string]any{"notebookId": "shared", "title": "New", "body": "body", "templateId": "custom"})
			revoke(f)
			_, err = f.svc.Accept(queued["proposalId"].(string))
			require.ErrorContains(t, err, "Unknown template")
			assert.Empty(t, f.lib.data.Notes)
		})
	}
}

func TestCustomTemplateCatalogPrefersBuiltinsOnIDCollision(t *testing.T) {
	f := newAgentFixture(t)
	builtin := builtinTemplates()[0]
	f.lib.data.Templates = []domain.Template{{ID: builtin.ID, Title: "Private collision", Body: "Secret"}, {ID: "custom", Title: "Custom", Body: "Body"}}
	_, err := f.svc.Configure(true, []string{"shared", "second"}, true, nil, true, true)
	require.NoError(t, err)
	f.connect()
	catalog := f.call("list_templates", nil)["templates"].([]TemplateOutputData)
	count := 0
	for _, entry := range catalog {
		assert.NotContains(t, entry.Title, "Private collision")
		assert.NotContains(t, entry.Body, "Secret")
		if entry.ID == builtin.ID {
			count++
			assert.False(t, entry.Custom)
			assert.Equal(t, builtin.Title, entry.Title)
		}
	}
	assert.Equal(t, 1, count)
}

func TestCustomTemplateSettingSurvivesWithoutRestoringAccess(t *testing.T) {
	f := newAgentFixture(t)
	noRestore := false
	_, err := f.svc.Configure(true, []string{"shared"}, true, &noRestore, false, true)
	require.NoError(t, err)
	assert.True(t, f.settings.value.ShareCustomTemplates)
	assert.False(t, f.settings.value.Enabled)
	f.svc.Suspend()
	reopened := New(f.lib, f.settings, "")
	assert.False(t, reopened.Get().Enabled)
	assert.True(t, reopened.Get().ShareCustomTemplates)
	_, err = reopened.Configure(true, []string{"shared"}, true, nil, false)
	require.NoError(t, err)
	assert.True(t, reopened.Get().ShareCustomTemplates)
}

func TestCustomTemplateInstructionsDoNotLeakThroughBody(t *testing.T) {
	f := newAgentFixture(t)
	f.lib.data.Templates = []domain.Template{{ID: "custom", Title: "Custom", Body: "# body\n\n<!-- agent -->secret<!-- /agent -->"}}
	_, err := f.svc.Configure(true, []string{"shared"}, true, nil, true, true)
	require.NoError(t, err)
	f.connect()
	response := f.call("create_note", map[string]any{"notebookId": "shared", "title": "N", "body": "# body\n\n<!-- agent -->secret<!-- /agent -->", "templateId": "custom"})
	note := f.lib.data.NoteByID(response["id"].(string))
	require.NotNil(t, note)
	assert.False(t, strings.Contains(note.Body, "secret"))
}
