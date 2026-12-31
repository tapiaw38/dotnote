package commandsocket_test

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"

	"dotnote/internal/adapters/commandhandler"
	"dotnote/internal/adapters/commandsocket"
	"dotnote/internal/adapters/datasources/terminalsettings"
	"dotnote/internal/adapters/integrations/commandclient"
	"dotnote/internal/domain"
	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/platform/config"
	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/terminal"

	"github.com/stretchr/testify/require"
)

func TestLargeSaveAndOversizedRequest(t *testing.T) {
	profile := config.Profile{Dir: t.TempDir()}
	session := bootstrap.Open(profile)
	require.NoError(t, session.LockError)
	defer session.Lock.Close()
	defer session.Context.Close()
	require.NoError(t, terminalsettings.New(profile.Dir).Save(true))
	host := commandsocket.NewHost(profile.Dir, commandhandler.Handler{Library: session.Context.Usecases.Library, Terminal: session.Context.Usecases.Terminal})
	require.NoError(t, host.Start())
	defer host.Stop()
	client := commandclient.New(profile.Dir)
	body := strings.Repeat("<>&", domain.MaxNoteBytes/3) + strings.Repeat("<", domain.MaxNoteBytes%3)
	response, err := client.Call(context.Background(), commandclient.Request{Action: "create", Title: "large", Body: body})
	require.NoError(t, err)
	require.Empty(t, response.Error)
	var created terminal.CreateNoteOutput
	require.NoError(t, json.Unmarshal(response.Data, &created))
	changed := body[:len(body)-1] + ">"
	response, err = client.Call(context.Background(), commandclient.Request{Action: "save", ID: created.Data.ID, BaseTitle: "large", Title: "large", BaseBody: body, Body: changed})
	require.NoError(t, err)
	require.Empty(t, response.Error)
	var saved library.SaveNoteEditOutput
	require.NoError(t, json.Unmarshal(response.Data, &saved))
	require.Equal(t, changed, saved.Data.Note.Body)
	response, err = client.Call(context.Background(), commandclient.Request{Action: "resolve", Reference: strings.Repeat("x", 17<<20)})
	require.NoError(t, err)
	require.Contains(t, response.Error, "16 MiB")
}

func TestHostChecksPermissionAndEmitsChanges(t *testing.T) {
	profile := config.Profile{Dir: t.TempDir()}
	session := bootstrap.Open(profile)
	require.NoError(t, session.LockError)
	require.NoError(t, session.RecoveryError)
	defer session.Lock.Close()
	defer session.Context.Close()
	var changes atomic.Int32
	host := commandsocket.NewHost(profile.Dir, commandhandler.Handler{Library: session.Context.Usecases.Library, Terminal: session.Context.Usecases.Terminal, OnChange: func() { changes.Add(1) }})
	require.NoError(t, host.Start())
	defer host.Stop()
	client := commandclient.New(profile.Dir)
	response, err := client.Call(context.Background(), commandclient.Request{Action: "search"})
	require.NoError(t, err)
	require.Contains(t, response.Error, "Preferences")
	require.Zero(t, changes.Load())
	require.NoError(t, terminalsettings.New(profile.Dir).Save(true))
	response, err = client.Call(context.Background(), commandclient.Request{Action: "create", Title: "test"})
	require.NoError(t, err)
	require.Empty(t, response.Error)
	var created terminal.CreateNoteOutput
	require.NoError(t, json.Unmarshal(response.Data, &created))
	require.NotEmpty(t, created.Data.ID)
	require.EqualValues(t, 1, changes.Load())
	response, err = client.Call(context.Background(), commandclient.Request{Action: "read", ID: created.Data.ID})
	require.NoError(t, err)
	require.Empty(t, response.Error)
	require.EqualValues(t, 1, changes.Load())
	require.NoError(t, terminalsettings.New(profile.Dir).Save(false))
	response, err = client.Call(context.Background(), commandclient.Request{Action: "append", ID: created.Data.ID, Body: "no"})
	require.NoError(t, err)
	require.NotEmpty(t, response.Error)
	require.EqualValues(t, 1, changes.Load())
}
