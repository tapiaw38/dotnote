//go:build !android && !ios

package mobile_test

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"dotnote/internal/adapters/integrations/keyring"
	"dotnote/internal/adapters/integrations/synccloud"
	"dotnote/internal/adapters/integrations/synccloud/memory"
	wailsadapter "dotnote/internal/adapters/wails"
	"dotnote/internal/platform/bootstrap"
	mobile "dotnote/internal/platform/bootstrap/mobile"
	"dotnote/internal/platform/bootstrap/syncwiring"
	"dotnote/internal/platform/config"
	"dotnote/internal/usecases/cloudsync"
	"dotnote/internal/usecases/cloudsync/engine"

	zalando "github.com/zalando/go-keyring"
)

type profileSecrets struct {
	mu     sync.Mutex
	values map[string]string
}

func (s *profileSecrets) Get(id string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.values[id], nil
}

func (s *profileSecrets) Set(id, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[id] = value
	return nil
}

func (s *profileSecrets) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.values, id)
	return nil
}

type profileEvents struct{}

func (profileEvents) Emit(string, string) {}

type syncCore struct {
	client  *memory.Client
	mu      sync.Mutex
	pending map[string][]byte
	base    string
}

func (f *syncCore) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if strings.HasPrefix(r.URL.Path, "/object/") {
		id := strings.TrimPrefix(r.URL.Path, "/object/")
		if r.Method == http.MethodPut {
			body, _ := io.ReadAll(r.Body)
			f.mu.Lock()
			f.pending[id] = body
			f.mu.Unlock()
			return
		}
		objects, err := f.client.Download(ctx, r.URL.Query().Get("library_id"), []string{id})
		if err != nil || len(objects) == 0 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write(objects[0].Data)
		return
	}
	if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if r.URL.Path == "/profile" {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data":{}}`))
		return
	}
	if r.URL.Path == "/profile/account" {
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"entitlements": []string{"sync"}, "storage": map[string]int{"quota_bytes": 1000000, "used_bytes": 0}}})
		return
	}
	respond := func(v any) { _ = json.NewEncoder(w).Encode(map[string]any{"data": v}) }
	fail := func(err error) {
		if err == nil {
			return
		}
		status, code := http.StatusInternalServerError, "sync:temporary"
		switch {
		case errors.Is(err, synccloud.ErrLibraryMissing):
			status, code = http.StatusNotFound, "sync:library:not-found"
		case errors.Is(err, synccloud.ErrLibraryExists):
			status, code = http.StatusConflict, "sync:library:exists"
		case errors.Is(err, synccloud.ErrLibraryMismatch):
			status, code = http.StatusConflict, "sync:library:mismatch"
		case errors.Is(err, synccloud.ErrObjectMissing):
			status, code = http.StatusNotFound, "sync:object:not-found"
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"code":"` + code + `"}`))
	}
	switch r.URL.Path {
	case "/sync/library":
		switch r.Method {
		case http.MethodGet:
			lib, err := f.client.GetLibrary(ctx)
			if err != nil {
				fail(err)
				return
			}
			if lib == nil {
				fail(synccloud.ErrLibraryMissing)
				return
			}
			respond(lib)
		case http.MethodPost:
			var lib synccloud.Library
			_ = json.NewDecoder(r.Body).Decode(&lib)
			out, err := f.client.CreateLibrary(ctx, lib)
			if err != nil {
				fail(err)
				return
			}
			respond(out)
		case http.MethodDelete:
			var body struct {
				LibraryID string `json:"library_id"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			fail(f.client.DeleteLibrary(ctx, body.LibraryID))
			if f.client != nil {
				respond(map[string]bool{"deleted": true})
			}
		}
	case "/sync/uploads":
		var body struct {
			Objects []struct {
				ID string `json:"object_id"`
			} `json:"objects"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		urls := make([]map[string]string, 0, len(body.Objects))
		for _, item := range body.Objects {
			urls = append(urls, map[string]string{"object_id": item.ID, "method": "PUT", "url": f.base + "/object/" + item.ID})
		}
		respond(map[string]any{"uploads": urls})
	case "/sync/commit":
		var body struct {
			LibraryID string             `json:"library_id"`
			Changes   []synccloud.Change `json:"changes"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		for _, change := range body.Changes {
			if change.Deleted {
				continue
			}
			f.mu.Lock()
			data, ok := f.pending[change.ObjectID]
			f.mu.Unlock()
			if !ok {
				continue
			}
			if err := f.client.Upload(ctx, body.LibraryID, []synccloud.Object{{ID: change.ObjectID, Data: data}}); err != nil {
				fail(err)
				return
			}
			f.mu.Lock()
			delete(f.pending, change.ObjectID)
			f.mu.Unlock()
		}
		out, err := f.client.Commit(ctx, body.LibraryID, body.Changes)
		if err != nil {
			fail(err)
			return
		}
		respond(map[string]any{"results": out})
	case "/sync/downloads":
		var body struct {
			LibraryID string   `json:"library_id"`
			IDs       []string `json:"object_ids"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		urls := make([]map[string]string, 0, len(body.IDs))
		for _, id := range body.IDs {
			urls = append(urls, map[string]string{"object_id": id, "method": "GET", "url": f.base + "/object/" + id + "?library_id=" + body.LibraryID})
		}
		respond(map[string]any{"downloads": urls})
	case "/sync/changes":
		cursor, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
		out, err := f.client.Changes(ctx, r.URL.Query().Get("library_id"), cursor)
		if err != nil {
			fail(err)
			return
		}
		respond(out)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func TestMobileAndDesktopProfilesSync(t *testing.T) {
	zalando.MockInit()
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/user/me" {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"username": "user", "email": "ada@example.com"}})
			return
		}
		if r.URL.Path != "/auth/refresh" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		payload, _ := json.Marshal(map[string]int64{"exp": time.Now().Add(time.Hour).Unix()})
		token := "aaa." + base64.RawURLEncoding.EncodeToString(payload) + ".sig"
		_ = json.NewEncoder(w).Encode(map[string]any{"token": token, "refresh_token": "refresh-1", "data": map[string]string{"username": "user", "email": "ada@example.com"}})
	}))
	defer auth.Close()
	fake := &syncCore{client: memory.NewServer(0).Client(), pending: map[string][]byte{}}
	core := httptest.NewServer(fake)
	defer core.Close()
	fake.base = core.URL

	firstDir := t.TempDir()
	firstSecrets := &profileSecrets{values: map[string]string{}}
	prepareCloudProfile(t, firstDir, auth.URL, core.URL)
	first, err := mobile.Open(firstDir, "UTC", firstSecrets, profileEvents{})
	if err != nil {
		t.Fatal(err)
	}
	seedMobileRefresh(t, firstSecrets, firstDir)
	started, err := first.CloudSync.StartSyncSetup()
	if err != nil || started.Data.Mode != "new" || started.Data.RecoveryCode == "" {
		_ = first.Close()
		t.Fatalf("%+v %v", started, err)
	}
	code := started.Data.RecoveryCode
	if _, err := first.CloudSync.ConfirmSyncSetup(wailsadapter.ConfirmSyncSetupRequest{LastGroup: code[strings.LastIndex(code, "-")+1:]}); err != nil {
		_ = first.Close()
		t.Fatal(err)
	}
	if _, err := first.Library.CreateNote(wailsadapter.CreateNoteRequest{ID: "mobile-a", Title: "From mobile A", Body: "one", Tags: []string{}, Status: "Active"}); err != nil {
		_ = first.Close()
		t.Fatal(err)
	}
	syncMobile(t, first)
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	secondDir := t.TempDir()
	secondSecrets := &profileSecrets{values: map[string]string{}}
	prepareCloudProfile(t, secondDir, auth.URL, core.URL)
	second, err := mobile.Open(secondDir, "UTC", secondSecrets, profileEvents{})
	if err != nil {
		t.Fatal(err)
	}
	seedMobileRefresh(t, secondSecrets, secondDir)
	joined, err := second.CloudSync.StartSyncSetup()
	if err != nil || joined.Data.Mode != "join" {
		_ = second.Close()
		t.Fatalf("%+v %v", joined, err)
	}
	if _, err := second.CloudSync.JoinSync(wailsadapter.JoinSyncRequest{Code: code}); err != nil {
		_ = second.Close()
		t.Fatal(err)
	}
	syncMobile(t, second)
	requireNote(t, second.Library, "From mobile A")
	if _, err := second.Library.CreateNote(wailsadapter.CreateNoteRequest{ID: "mobile-b", Title: "From mobile B", Body: "two", Tags: []string{}, Status: "Active"}); err != nil {
		_ = second.Close()
		t.Fatal(err)
	}
	syncMobile(t, second)
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}

	desktopDir := t.TempDir()
	prepareCloudProfile(t, desktopDir, auth.URL, core.URL)
	if err := keyring.NewNamed("dotnote-cloud", desktopDir).Set("refresh-token", "refresh-1"); err != nil {
		t.Fatal(err)
	}
	session := bootstrap.Open(config.Profile{Dir: desktopDir})
	identity := syncwiring.NewSession(session.Context.Integrations.CloudAccount)
	service := cloudsync.NewService(session.Context.Repositories.Library, engine.AdaptClient(session.Context.Integrations.CloudStore), syncwiring.NewSecrets(desktopDir, identity), identity, engine.RealClock{}, session.Context.Repositories.Attachments, nil, nil)
	session.Context.SetSyncEditListener(service.NotifyEdit)
	service.Start()
	syncAPI := wailsadapter.NewCloudSyncAPI(cloudsync.NewUsecases(service))
	libraryAPI := wailsadapter.NewLibraryAPI(session.Context.Usecases.Library)
	desktopJoin, err := syncAPI.StartSyncSetup()
	if err != nil || desktopJoin.Data.Mode != "join" {
		closeDesktop(service, session)
		t.Fatalf("%+v %v", desktopJoin, err)
	}
	if _, err := syncAPI.JoinSync(wailsadapter.JoinSyncRequest{Code: code}); err != nil {
		closeDesktop(service, session)
		t.Fatal(err)
	}
	syncDesktop(t, syncAPI)
	requireNote(t, libraryAPI, "From mobile A")
	requireNote(t, libraryAPI, "From mobile B")
	if _, err := libraryAPI.CreateNote(wailsadapter.CreateNoteRequest{ID: "desktop", Title: "From desktop", Body: "three", Tags: []string{}, Status: "Active"}); err != nil {
		closeDesktop(service, session)
		t.Fatal(err)
	}
	syncDesktop(t, syncAPI)
	closeDesktop(service, session)

	again, err := mobile.Open(firstDir, "UTC", firstSecrets, profileEvents{})
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	seedMobileRefresh(t, firstSecrets, firstDir)
	syncMobile(t, again)
	requireNote(t, again.Library, "From mobile B")
	requireNote(t, again.Library, "From desktop")
}

func prepareCloudProfile(t *testing.T, dir, authURL, coreURL string) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"authUrl": authURL, "coreUrl": coreURL})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "cloud-settings.json"), body, 0o600); err != nil {
		t.Fatal(err)
	}
}

func seedMobileRefresh(t *testing.T, secrets *profileSecrets, dir string) {
	t.Helper()
	sum := sha256.Sum256([]byte(dir))
	if err := secrets.Set("dotnote-cloud:"+hex.EncodeToString(sum[:])+":refresh-token", "refresh-1"); err != nil {
		t.Fatal(err)
	}
}

func syncMobile(t *testing.T, session *mobile.Session) {
	t.Helper()
	var last error
	for range 4 {
		if _, last = session.CloudSync.SyncNow(); last == nil {
			return
		}
	}
	t.Fatal(last)
}

func syncDesktop(t *testing.T, api *wailsadapter.CloudSyncAPI) {
	t.Helper()
	var last error
	for range 4 {
		if _, last = api.SyncNow(); last == nil {
			return
		}
	}
	t.Fatal(last)
}

func requireNote(t *testing.T, api *wailsadapter.LibraryAPI, title string) {
	t.Helper()
	found, err := api.SearchNotes(wailsadapter.SearchNotesRequest{Search: title})
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(found)
	if err != nil || !strings.Contains(string(encoded), title) {
		t.Fatalf("%s %s %v", title, encoded, err)
	}
}

func closeDesktop(service *cloudsync.Service, session bootstrap.Session) {
	service.Close()
	if session.Context != nil {
		_ = session.Context.Close()
	}
	if session.Lock != nil {
		_ = session.Lock.Close()
	}
}
