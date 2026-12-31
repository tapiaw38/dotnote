package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"dotnote/internal/adapters/datasources/repositories"
	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/integrations/commandclient"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/platform/search"
	"dotnote/internal/usecases/agent/bridge"
	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/library/librarytest"

	"github.com/stretchr/testify/require"
)

type originSettings struct{}

func (originSettings) Load() (bridge.Settings, error) { return bridge.Settings{}, nil }
func (originSettings) Save(bridge.Settings) error     { return nil }

type canonicalRepository struct{ libraryrepo.Repository }

func (r canonicalRepository) ListNotes(ctx context.Context, options libraryrepo.ListNotesFilterOptions) ([]domain.Note, error) {
	lib, err := r.GetLibrary(ctx)
	if err != nil {
		return nil, err
	}
	return search.VisibleNotes(lib, search.Options(options)), nil
}

type originBackend struct {
	Backend
	search library.SearchNotesUsecase
}

func (b originBackend) Search(ctx context.Context, query string) (commandclient.Response, error) {
	result, err := b.search.Execute(ctx, library.SearchNotesInput{Search: query})
	if err != nil {
		return commandclient.Response{}, err
	}
	return encodeTestResponse(result), nil
}

func TestOriginSearchAcrossCLIAppAndAgent(t *testing.T) {
	ctx := context.Background()
	profile := t.TempDir()
	store, err := librarytest.OpenLegacy(profile, filepath.Join(profile, "notes.json"))
	require.NoError(t, err)
	defer store.Close()
	book := "shared"
	notes := []domain.Note{
		{ID: "a", Title: "One", Body: "text", NotebookID: &book, Status: domain.NoteStatusActive, UpdatedAt: 3, Origin: &domain.NoteOrigin{Project: "ÁREA pagos", Branch: "feat/login_%"}},
		{ID: "b", Title: "Two", Body: "text", NotebookID: &book, Status: domain.NoteStatusActive, UpdatedAt: 2, Origin: &domain.NoteOrigin{Project: "api", Branch: "main"}},
		{ID: "c", Title: "Three", Body: "text", NotebookID: &book, Status: domain.NoteStatusActive, UpdatedAt: 1},
	}
	require.NoError(t, store.Initialize(&domain.Library{Notebooks: []domain.Notebook{{ID: book, Name: "Shared"}}, Notes: notes}))
	stores := &repositories.Repositories{Library: store.Repo}
	factory := appcontext.NewFactory(stores, nil, appcontext.Config{})
	app := library.NewSearchNotesUsecase(factory)
	agent := bridge.New(bridge.NewLibrary(store.Repo), originSettings{}, "")
	defer agent.Close()
	_, err = agent.Configure(true, []string{book}, false, nil)
	require.NoError(t, err)
	sid := agent.NewSession()
	_, err = agent.Dispatch(sid, "hello", map[string]any{"name": "test", "project": "test"})
	require.NoError(t, err)
	queries := map[string][]string{
		`repo:"área pagos"`:              {"a"},
		`repo:area`:                      {},
		`branch:"feat/login_%"`:          {"a"},
		`repo:"área pagos" -branch:main`: {"a"},
		`-repo:api`:                      {"a", "c"},
		`-branch:"feat/login_%"`:         {"b", "c"},
	}
	for _, dirty := range []bool{false, true} {
		if dirty {
			stores.Library = canonicalRepository{store.Repo}
		}
		for query, expected := range queries {
			appResult, appErr := app.Execute(ctx, library.SearchNotesInput{Search: query})
			require.Nil(t, appErr)
			var appIDs []string
			for _, note := range appResult.Data {
				appIDs = append(appIDs, note.ID)
			}
			var output bytes.Buffer
			r := runner{backend: originBackend{search: app}, out: &output}
			args, err := parse([]string{"ls", query, "--json"})
			require.NoError(t, err)
			require.NoError(t, r.execute(ctx, args))
			var listed struct {
				Notes []library.NoteOutputData `json:"notes"`
			}
			require.NoError(t, json.Unmarshal(output.Bytes(), &listed))
			var cliIDs []string
			for _, note := range listed.Notes {
				cliIDs = append(cliIDs, note.ID)
			}
			result, err := agent.Dispatch(sid, "search_notes", map[string]any{"query": query, "limit": 40})
			require.NoError(t, err)
			var agentIDs []string
			for _, note := range result.(map[string]any)["notes"].([]map[string]any) {
				agentIDs = append(agentIDs, note["id"].(string))
			}
			require.ElementsMatch(t, expected, appIDs, query)
			require.ElementsMatch(t, appIDs, cliIDs, query)
			require.ElementsMatch(t, appIDs, agentIDs, query)
		}
	}
}

type originReadBackend struct{ Backend }

func (originReadBackend) Resolve(context.Context, string) (commandclient.Response, error) {
	return encodeTestResponse(library.ResolveNoteOutput{Data: library.ResolveNoteOutputData{ID: "note"}}), nil
}
func (originReadBackend) Read(context.Context, string) (commandclient.Response, error) {
	return encodeTestResponse(library.GetNoteOutput{Data: library.NoteOutputData{ID: "note", Title: "Title", Body: "Body", Status: "Active", Origin: &library.NoteOriginOutputData{Client: "private-client", Project: "private-project", Branch: "private-branch", Commit: "abcdef0"}}}), nil
}

func TestCatAndShowOmitOrigin(t *testing.T) {
	for _, args := range [][]string{{"cat", "note"}, {"cat", "note", "--json"}, {"show", "note"}} {
		var output bytes.Buffer
		r := runner{backend: originReadBackend{}, out: &output}
		parsed, err := parse(args)
		require.NoError(t, err)
		require.NoError(t, r.execute(context.Background(), parsed))
		require.Contains(t, output.String(), "Body")
		for _, marker := range []string{"origin", "private-client", "private-project", "private-branch", "abcdef0"} {
			require.NotContains(t, output.String(), marker)
		}
	}
}
