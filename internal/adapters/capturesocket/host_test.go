package capturesocket_test

import (
	"context"
	"dotnote/internal/adapters/capturesocket"
	"dotnote/internal/adapters/datasources/repositories"
	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/platform/appcontext"
	"os"
	"testing"
	"time"

	"dotnote/internal/domain"
	"dotnote/internal/usecases/capture"
	"dotnote/internal/usecases/library/librarytest"

	"github.com/stretchr/testify/require"
)

func TestCaptureHostSavesToSelectedNotebookAndDiscardsEmpty(t *testing.T) {
	dir, err := os.MkdirTemp("", "dn")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	store := librarytest.OpenStore(t, dir)
	require.NoError(t, store.Initialize(context.Background(), templates.StarterLibrary()))
	svc := librarytest.New(store)
	lib, err := svc.LoadLibrary()
	require.NoError(t, err)
	inboxID := lib.Notebooks[0].ID
	selected := inboxID
	saved := make(chan domain.Note, 2)
	factory := appcontext.NewFactory(&repositories.Repositories{Library: store}, nil, appcontext.Config{})
	host := capturesocket.NewHost(dir, capture.NewUsecases(factory), func() *string { return &selected }, func(output capture.SaveQuickNoteOutput) {
		saved <- domain.Note{Title: output.Data.Note.Title}
	})
	require.NoError(t, host.Start())
	defer host.Stop()
	client := capturesocket.NewClient(dir)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	ctxInfo, err := client.Context(ctx)
	require.NoError(t, err)
	require.NotNil(t, ctxInfo)
	require.Equal(t, inboxID, *ctxInfo)
	discard, err := client.Save(ctx, "  ", " \n")
	require.NoError(t, err)
	require.True(t, discard.Discarded)
	afterDiscard, err := svc.LoadLibrary()
	require.NoError(t, err)
	require.Len(t, afterDiscard.Notes, len(lib.Notes))
	res, err := client.Save(ctx, "Quick thought", "Run it with --flag -- and --- stays")
	require.NoError(t, err)
	require.True(t, res.Created)
	require.NotEmpty(t, res.ID)
	select {
	case note := <-saved:
		require.Equal(t, "Quick thought", note.Title)
	case <-time.After(2 * time.Second):
		t.Fatal("saved callback not called")
	}
	after, err := svc.LoadLibrary()
	require.NoError(t, err)
	var found *domain.Note
	for i := range after.Notes {
		if after.Notes[i].ID == res.ID {
			found = &after.Notes[i]
		}
	}
	require.NotNil(t, found)
	require.Equal(t, inboxID, *found.NotebookID)
	require.Equal(t, "Run it with --flag -- and --- stays", found.Body)
}
