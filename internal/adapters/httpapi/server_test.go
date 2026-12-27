package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dotnote/internal/adapters/datasources/localapisettings"
	"dotnote/internal/adapters/datasources/repositories"
	"dotnote/internal/adapters/httpapi"
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/library/librarytest"
	"dotnote/internal/usecases/localapi"
)

type memSecrets struct{ values map[string]string }

func (m *memSecrets) Get(k string) (string, error) {
	if v, ok := m.values[k]; ok {
		return v, nil
	}
	return "", os.ErrNotExist
}
func (m *memSecrets) Set(k, v string) error { m.values[k] = v; return nil }
func (m *memSecrets) Delete(k string) error { delete(m.values, k); return nil }

func freePort(t *testing.T) int {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	return port
}

type localAPI struct {
	server   *httpapi.Server
	usecases localapi.Usecases
}

func (a localAPI) State() localapi.StateOutputData {
	output, err := a.usecases.GetState.Execute(context.Background(), localapi.GetStateInput{})
	if err != nil {
		panic(err)
	}
	return output.Data
}

func (a localAPI) Configure(enabled bool, port int, readOnly bool) (localapi.StateOutputData, error) {
	output, err := a.usecases.Configure.Execute(context.Background(), localapi.ConfigureInput{Enabled: enabled, Port: port, ReadOnly: readOnly})
	if err != nil {
		return localapi.StateOutputData{}, err
	}
	return output.Data, nil
}

func (a localAPI) RegenerateToken() (localapi.StateOutputData, error) {
	output, err := a.usecases.RegenerateToken.Execute(context.Background(), localapi.RegenerateTokenInput{})
	if err != nil {
		return localapi.StateOutputData{}, err
	}
	return output.Data, nil
}

func (a localAPI) Stop() { _ = a.server.Stop() }

func setup(t *testing.T) (string, *librarytest.Service, localAPI, *memSecrets, *int) {
	dir := t.TempDir()
	lib := librarytest.New(librarytest.OpenStore(t, dir))
	secrets := &memSecrets{values: map[string]string{}}
	server := httpapi.NewServer()
	server.SetHandler(httpapi.NewRouter(server, lib.Usecases))
	changes := 0
	server.SetOnChange(func() { changes++ })
	factory := appcontext.NewFactory(
		&repositories.Repositories{LocalAPI: localapisettings.New(dir)},
		&integrations.Integrations{LocalAPI: server, LocalAPISecrets: secrets},
		appcontext.Config{},
	)
	return dir, lib, localAPI{server: server, usecases: localapi.NewUsecases(factory)}, secrets, &changes
}

var client = &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}

func do(t *testing.T, method, url, token string, body any) (int, map[string]any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, _ := json.Marshal(body)
		reader = bytes.NewReader(encoded)
	}
	req, _ := http.NewRequest(method, url, reader)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestHTTPAPIOffByDefaultAuthReadOnlyAndLoopback(t *testing.T) {
	dir, _, svc, secrets, _ := setup(t)
	defer svc.Stop()
	if state := svc.State(); state.Enabled || state.Running || state.Port != domain.DefaultLocalAPIPort {
		t.Fatalf("default state = %+v", state)
	}
	port := freePort(t)
	state, err := svc.Configure(true, port, false)
	if err != nil {
		t.Fatal(err)
	}
	if !state.Running || state.Token == "" || state.Addr != "http://127.0.0.1:"+itoa(port) {
		t.Fatalf("configured state = %+v", state)
	}
	if secrets.values["token"] != state.Token {
		t.Fatal("token not stored in keyring")
	}
	settings, _ := os.ReadFile(filepath.Join(dir, "http-api.json"))
	if strings.Contains(string(settings), state.Token) || strings.Contains(string(settings), "token") {
		t.Fatal("token written to profile settings")
	}
	base := state.Addr
	if code, _ := do(t, "GET", base+"/notes", "", nil); code != 401 {
		t.Fatalf("missing token status = %d", code)
	}
	if code, _ := do(t, "GET", base+"/notes", "wrong", nil); code != 401 {
		t.Fatalf("wrong token status = %d", code)
	}
	if code, _ := do(t, "GET", base+"/notes", state.Token, nil); code != 200 {
		t.Fatalf("valid token status = %d", code)
	}
	old := state.Token
	regenerated, err := svc.RegenerateToken()
	if err != nil || regenerated.Token == old || regenerated.Token == "" {
		t.Fatalf("regenerate = %+v err=%v", regenerated, err)
	}
	if code, _ := do(t, "GET", base+"/notes", old, nil); code != 401 {
		t.Fatalf("old token status = %d", code)
	}
	state = regenerated
	if code, _ := do(t, "GET", base+"/notes", state.Token, nil); code != 200 {
		t.Fatalf("new token status = %d", code)
	}
	state, err = svc.Configure(true, port, true)
	if err != nil {
		t.Fatal(err)
	}
	if code, _ := do(t, "POST", base+"/notes", state.Token, map[string]any{"title": "X", "body": "x"}); code != 403 {
		t.Fatalf("read-only POST status = %d", code)
	}
	if code, _ := do(t, "GET", base+"/notes", state.Token, nil); code != 200 {
		t.Fatalf("read-only GET status = %d", code)
	}
}

func TestHTTPAPINotesNotebooksTagsVersionConflictAndEvents(t *testing.T) {
	_, lib, svc, _, changes := setup(t)
	defer svc.Stop()
	port := freePort(t)
	state, err := svc.Configure(true, port, false)
	if err != nil {
		t.Fatal(err)
	}
	base := state.Addr
	token := state.Token
	libData, _ := lib.LoadLibrary()
	notebookID := libData.Notebooks[0].ID
	code, created := do(t, "POST", base+"/notes", token, map[string]any{
		"notebookId": notebookID, "title": "API note", "body": "# Hello", "tags": []string{"release"}, "status": "Active",
	})
	if code != 201 || created["id"] == nil || *changes != 1 {
		t.Fatalf("create status=%d note=%+v changes=%d", code, created, *changes)
	}
	id := created["id"].(string)
	version := created["updatedAt"].(float64)
	code, listed := do(t, "GET", base+"/notes?q="+url.QueryEscape("title:api tag:release status:Active"), token, nil)
	if code != 200 || len(asSlice(listed["notes"])) != 1 || len(listed) != 1 {
		t.Fatalf("search status=%d body=%+v", code, listed)
	}
	if code, _ := do(t, "GET", base+"/notes/"+id, token, nil); code != 200 {
		t.Fatalf("get note status=%d", code)
	}
	code, _ = do(t, "PATCH", base+"/notes/"+id, token, map[string]any{"version": version - 1, "title": "Stale"})
	if code != 409 {
		t.Fatalf("stale patch status=%d", code)
	}
	code, updated := do(t, "PATCH", base+"/notes/"+id, token, map[string]any{
		"version": version, "title": "Updated", "body": "new body", "tags": []string{"release", "api"}, "status": "Completed",
	})
	if code != 200 || updated["title"] != "Updated" || updated["status"] != "Completed" || len(asSlice(updated["tags"])) != 2 {
		t.Fatalf("patch status=%d note=%+v", code, updated)
	}
	revisions := asSlice(updated["revisions"])
	if len(revisions) == 0 {
		t.Fatal("API update did not record a revision")
	}
	if code, body := do(t, "GET", base+"/notebooks", token, nil); code != 200 || len(asSlice(body["notebooks"])) == 0 {
		t.Fatalf("notebooks status=%d body=%+v", code, body)
	}
	code, tagBody := do(t, "GET", base+"/tags", token, nil)
	tags := asSlice(tagBody["tags"])
	joined, _ := json.Marshal(tags)
	if code != 200 || !strings.Contains(string(joined), "release") || !strings.Contains(string(joined), "api") {
		t.Fatalf("tags status=%d body=%+v", code, tagBody)
	}
	code, trashed := do(t, "DELETE", base+"/notes/"+id, token, nil)
	if code != 200 || trashed["deletedAt"] == nil {
		t.Fatalf("delete status=%d note=%+v", code, trashed)
	}
	if *changes < 3 {
		t.Fatalf("change events = %d", *changes)
	}
}

func TestHTTPAPIErrorsUseCatalogCodesAndStatuses(t *testing.T) {
	_, _, svc, _, _ := setup(t)
	defer svc.Stop()
	state, err := svc.Configure(true, freePort(t), false)
	if err != nil {
		t.Fatal(err)
	}
	tests := map[string]struct {
		method, path string
		body         any
		status       int
		code         string
	}{
		"when the note does not exist":   {"GET", "/notes/missing", nil, 404, "note:get:not-found"},
		"when the status is unknown":     {"POST", "/notes", map[string]any{"title": "T", "status": "Later"}, 400, "note:status:invalid"},
		"when the title is missing":      {"POST", "/notes", map[string]any{"body": "b"}, 400, "note:title:invalid"},
		"when the version is missing":    {"PATCH", "/notes/missing", map[string]any{}, 400, "note:version:invalid"},
		"when the route does not exist":  {"GET", "/nothing", nil, 404, "api:route:not-found"},
		"when the method is not allowed": {"PUT", "/tags", nil, 405, "api:method:invalid"},
		"when deleting a missing note":   {"DELETE", "/notes/missing", nil, 404, "note:get:not-found"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			status, body := do(t, tc.method, state.Addr+tc.path, state.Token, tc.body)
			if status != tc.status || body["code"] != tc.code || body["message"] == "" {
				t.Fatalf("status=%d body=%+v", status, body)
			}
		})
	}
}

func asSlice(value any) []any {
	s, _ := value.([]any)
	return s
}
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var out []byte
	for n > 0 {
		out = append([]byte{byte('0' + n%10)}, out...)
		n /= 10
	}
	return string(out)
}
