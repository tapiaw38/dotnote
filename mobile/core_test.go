package mobile

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type memorySecrets struct {
	mu     sync.Mutex
	values map[string]string
}

func (m *memorySecrets) Get(id string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.values[id], nil
}

func (m *memorySecrets) Set(id, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.values[id] = value
	return nil
}

func (m *memorySecrets) Delete(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.values, id)
	return nil
}

type memoryEvents struct {
	mu    sync.Mutex
	names []string
}

func (m *memoryEvents) Emit(name string, payload string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.names = append(m.names, name+" "+payload)
}

func openCore(t *testing.T) (*Core, *memorySecrets, string) {
	t.Helper()
	dir := t.TempDir()
	secrets := &memorySecrets{values: map[string]string{}}
	core, err := Open(dir, "UTC", secrets, &memoryEvents{})
	require.NoError(t, err)
	t.Cleanup(func() { _ = core.Close() })
	return core, secrets, dir
}

func callData(t *testing.T, core *Core, method, request string) json.RawMessage {
	t.Helper()
	response := core.Call(method, request)
	var envelope struct {
		Data json.RawMessage `json:"data"`
		Code string          `json:"code"`
	}
	require.NoError(t, json.Unmarshal([]byte(response), &envelope), response)
	require.Empty(t, envelope.Code, response)
	return envelope.Data
}

func TestNotesRoundTrip(t *testing.T) {
	core, _, dir := openCore(t)
	created := callData(t, core, "LibraryAPI.CreateNote", `[{"id":"note-1","title":"Draft","body":"one","tags":[],"status":"Active"}]`)
	var createdNote struct {
		Data struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(created, &createdNote))
	require.Equal(t, "note-1", createdNote.Data.ID)
	edited := callData(t, core, "LibraryAPI.UpdateNote", `[{"id":"note-1","title":"Edited","body":"two"}]`)
	require.Contains(t, string(edited), `"title":"Edited"`)
	listed := callData(t, core, "LibraryAPI.SearchNotes", `[{"search":"Edited"}]`)
	require.Contains(t, string(listed), `"id":"note-1"`)
	require.NoError(t, core.Close())
	reopened, err := Open(dir, "UTC", &memorySecrets{values: map[string]string{}}, &memoryEvents{})
	require.NoError(t, err)
	defer reopened.Close()
	again := callData(t, reopened, "LibraryAPI.SearchNotes", `[{"search":"Edited"}]`)
	require.Contains(t, string(again), `"title":"Edited"`)
}

func TestAttachmentMedia(t *testing.T) {
	core, _, _ := openCore(t)
	png := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00, 0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82}
	request, err := json.Marshal([]map[string]any{{"name": "dot.png", "data": png}})
	require.NoError(t, err)
	added := callData(t, core, "AttachmentAPI.AddAttachment", string(request))
	var reference struct {
		Data string `json:"data"`
	}
	require.NoError(t, json.Unmarshal(added, &reference))
	id := reference.Data[strings.LastIndex(reference.Data, "dotnote-asset:")+len("dotnote-asset:"):]
	id = strings.TrimSuffix(id, ")")
	media, err := core.Media(id)
	require.NoError(t, err)
	require.Equal(t, "image/png", media.Type)
	require.Equal(t, png, media.Data)
}

func TestCatalogAndDispatchErrors(t *testing.T) {
	core, _, _ := openCore(t)
	invalid := core.Call("LibraryAPI.CreateNote", `[{"id":"note-2","title":"Bad","status":"Nope"}]`)
	require.Contains(t, invalid, `"code":"note:status:invalid"`)
	missing := core.Call("AttachmentAPI.PickAttachment", `[]`)
	require.Contains(t, missing, `"code":"mobile:method:not-found"`)
	blocked := core.Call("AttachmentAPI.AttachFile", `[{"path":"/tmp/note.txt"}]`)
	require.Contains(t, blocked, `"code":"mobile:method:not-found"`)
	dialog := core.Call("DialogAPI.Open", `[]`)
	require.Contains(t, dialog, `"code":"mobile:method:not-found"`)
	badJSON := core.Call("LibraryAPI.SearchNotes", `{`)
	require.Contains(t, badJSON, `"code":"mobile:request:invalid"`)
}

func TestCallContainsPanic(t *testing.T) {
	core, _, _ := openCore(t)
	core.targets["LibraryAPI"] = panicAPI{}
	response := core.Call("LibraryAPI.SearchNotes", `[]`)
	require.Contains(t, response, `"code":"mobile:call:internal"`)
}

type panicAPI struct{}

func (panicAPI) SearchNotes() { panic("boom") }

func TestConcurrentCalls(t *testing.T) {
	core, _, _ := openCore(t)
	var group sync.WaitGroup
	for i := 0; i < 8; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			response := core.Call("LibraryAPI.SearchNotes", `[{"search":""}]`)
			require.Contains(t, response, `"data"`)
		}()
	}
	group.Wait()
}

func TestSecretsAndClosedCalls(t *testing.T) {
	core, secrets, _ := openCore(t)
	saved := core.Call("AIAPI.Save", `[{"provider":"openai","model":"gpt-5-mini","key":"secret-key-1"}]`)
	require.NotContains(t, saved, `"code"`)
	secrets.mu.Lock()
	stored := 0
	for _, value := range secrets.values {
		if value != "" {
			stored++
		}
	}
	secrets.mu.Unlock()
	require.Equal(t, 1, stored)
	session := core.Call("AccountAPI.Session", `[]`)
	require.NotContains(t, session, `"code"`)
	started := time.Now()
	core.Pause()
	require.Less(t, time.Since(started), 2*time.Second)
	require.NoError(t, core.Close())
	require.NoError(t, core.Close())
	closed := core.Call("LibraryAPI.SearchNotes", `[]`)
	require.Contains(t, closed, `"code":"mobile:core:conflict"`)
	_, err := core.Media("missing.png")
	require.Error(t, err)
}

func TestCapabilities(t *testing.T) {
	core, _, dir := openCore(t)
	require.JSONEq(t, `["App","LibraryAPI","SettingsAPI","UIStateAPI","MarkdownAPI","AttachmentAPI","AIAPI","AccountAPI","CloudSyncAPI","WebPageAPI"]`, core.Capabilities())
	var profile string
	require.NoError(t, json.Unmarshal(callData(t, core, "App.ProfilePath", `[]`), &profile))
	require.Equal(t, dir, profile)
}
