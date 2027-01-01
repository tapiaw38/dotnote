package mobile

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type gateAPI struct {
	started chan struct{}
	release chan struct{}
}

func (g gateAPI) SearchNotes() {
	close(g.started)
	<-g.release
}

type failingSecrets struct {
	*memorySecrets
	getErr    error
	deleteErr error
}

func (f *failingSecrets) Get(id string) (string, error) {
	if f.getErr != nil {
		return "", f.getErr
	}
	return f.memorySecrets.Get(id)
}

func (f *failingSecrets) Delete(id string) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	return f.memorySecrets.Delete(id)
}

func TestCapabilitiesMatchTargets(t *testing.T) {
	core, _, _ := openCore(t)
	var names []string
	require.NoError(t, json.Unmarshal([]byte(core.Capabilities()), &names))
	require.Equal(t, capabilityNames, names)
	require.Len(t, core.targets, len(capabilityNames))
	for _, name := range capabilityNames {
		require.Contains(t, core.targets, name)
	}
}

func TestLongCallDoesNotBlockShortCall(t *testing.T) {
	core, _, _ := openCore(t)
	gate := gateAPI{started: make(chan struct{}), release: make(chan struct{})}
	core.targets["LibraryAPI"] = gate
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_ = core.Call("LibraryAPI.SearchNotes", `[]`)
	}()
	select {
	case <-gate.started:
	case <-time.After(2 * time.Second):
		t.Fatal("long call did not start")
	}
	short := make(chan string, 1)
	go func() { short <- core.Call("AccountAPI.Session", `[]`) }()
	select {
	case response := <-short:
		require.Contains(t, response, `"data"`)
		require.NotContains(t, response, `"code"`)
	case <-time.After(2 * time.Second):
		t.Fatal("short call blocked")
	}
	select {
	case <-finished:
		t.Fatal("long call finished before the short call")
	default:
	}
	close(gate.release)
	<-finished
}

func TestPauseReturnsDuringLongCall(t *testing.T) {
	core, _, _ := openCore(t)
	gate := gateAPI{started: make(chan struct{}), release: make(chan struct{})}
	core.targets["LibraryAPI"] = gate
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_ = core.Call("LibraryAPI.SearchNotes", `[]`)
	}()
	select {
	case <-gate.started:
	case <-time.After(2 * time.Second):
		t.Fatal("long call did not start")
	}
	started := time.Now()
	core.Pause()
	require.Less(t, time.Since(started), 2500*time.Millisecond)
	select {
	case <-finished:
		t.Fatal("pause waited for the long call")
	default:
	}
	close(gate.release)
	<-finished
}

func TestSecretStoreErrorIsKeyringFailure(t *testing.T) {
	dir := t.TempDir()
	settings := []byte(`{"authUrl":"http://127.0.0.1:9","coreUrl":"http://127.0.0.1:9"}`)
	require.NoError(t, os.WriteFile(dir+"/cloud-settings.json", settings, 0o600))
	secrets := &failingSecrets{memorySecrets: &memorySecrets{values: map[string]string{}}}
	core, err := Open(dir, "UTC", secrets, &memoryEvents{})
	require.NoError(t, err)
	t.Cleanup(func() { _ = core.Close() })
	sum := sha256.Sum256([]byte(dir))
	scope := hex.EncodeToString(sum[:])
	require.NoError(t, secrets.Set("dotnote-cloud:"+scope+":refresh-token", "refresh-1"))
	secrets.getErr = errors.New("host keyring failed")
	account := core.Call("AccountAPI.Account", `[]`)
	require.Contains(t, account, `"code":"account:keyring:locked"`)
	require.NotContains(t, strings.ToLower(account), "does not exist")
	require.NotContains(t, account, "not-found")
	secrets.getErr = nil
	saved := core.Call("AIAPI.Save", `[{"provider":"openai","model":"gpt-5-mini","key":"secret-key-1"}]`)
	require.NotContains(t, saved, `"code"`)
	secrets.getErr = errors.New("host keyring failed")
	opened := core.Call("AIAPI.Test", `[{"id":"openai"}]`)
	require.Contains(t, opened, `"code":"ai:key-open:locked"`)
	require.NotContains(t, strings.ToLower(opened), "does not exist")
	secrets.getErr = nil
	secrets.deleteErr = errors.New("host keyring failed")
	signedOut := core.Call("AccountAPI.SignOut", `[]`)
	require.Contains(t, signedOut, `"code":"account:keyring:locked"`)
	require.NotContains(t, strings.ToLower(signedOut), "does not exist")
}
