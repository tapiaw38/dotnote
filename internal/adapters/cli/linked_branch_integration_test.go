package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	foldersyncstore "dotnote/internal/adapters/datasources/foldersync"
	"dotnote/internal/adapters/datasources/gitrepo"
	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/adapters/datasources/markdownio"
	"dotnote/internal/adapters/datasources/repositories"
	"dotnote/internal/adapters/integrations/commandclient"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/foldersync/engine"
	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/library/librarytest"

	"github.com/stretchr/testify/require"
)

type linkedBranchBackend struct {
	originBackend
	get     library.GetNoteUsecase
	resolve library.ResolveNoteUsecase
}

func (b linkedBranchBackend) Read(ctx context.Context, id string) (commandclient.Response, error) {
	result, err := b.get.Execute(ctx, library.GetNoteInput{NoteID: id})
	if err != nil {
		return commandclient.Response{}, err
	}
	return encodeTestResponse(result), nil
}
func (b linkedBranchBackend) Resolve(ctx context.Context, reference string) (commandclient.Response, error) {
	result, err := b.resolve.Execute(ctx, library.ResolveNoteInput{Reference: reference})
	if err != nil {
		return commandclient.Response{}, err
	}
	return encodeTestResponse(result), nil
}
func (b linkedBranchBackend) Notebooks(context.Context) (commandclient.Response, error) {
	return encodeTestResponse(library.ListNotebooksOutput{Data: []library.NotebookOutputData{{ID: "book", Name: "Notes"}}}), nil
}

func TestLinkedBranchStaysOutOfCLIOutput(t *testing.T) {
	profile, folder := t.TempDir(), t.TempDir()
	gitdir := filepath.Join(folder, ".git")
	require.NoError(t, os.Mkdir(gitdir, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(gitdir, "HEAD"), []byte("ref: refs/heads/private-linked-marker\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "Note.md"), []byte("ordinary body\n"), 0600))
	store := librarytest.OpenStore(t, profile)
	raw, err := libraryformat.MarshalLibrary(&domain.Library{Notebooks: []domain.Notebook{{ID: "book", Name: "Notes"}}, Notes: []domain.Note{}})
	require.NoError(t, err)
	require.NoError(t, store.Seed(raw))
	syncer := engine.New(store, markdownio.NewScanner(), foldersyncstore.New(profile), gitrepo.Reader{})
	_, err = syncer.Enable(folder, "book", nil)
	require.NoError(t, err)
	require.NoError(t, syncer.SyncNow())
	require.Equal(t, "private-linked-marker", syncer.Status()[0].Branch)
	factory := appcontext.NewFactory(&repositories.Repositories{Library: store}, nil, appcontext.Config{})
	backend := linkedBranchBackend{originBackend: originBackend{search: library.NewSearchNotesUsecase(factory)}, get: library.NewGetNoteUsecase(factory), resolve: library.NewResolveNoteUsecase(factory)}
	for _, arguments := range [][]string{{"ls"}, {"ls", "--json"}, {"cat", "Note"}, {"cat", "Note", "--json"}, {"show", "Note"}} {
		var output bytes.Buffer
		r := runner{backend: backend, out: &output}
		args, err := parse(arguments)
		require.NoError(t, err)
		require.NoError(t, r.execute(context.Background(), args), arguments)
		require.NotEmpty(t, output.String())
		require.NotContains(t, output.String(), "private-linked-marker", arguments)
	}
}
