package mobile_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	assets "dotnote/internal/adapters/assets"
	"dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/datasources/backupfiles"
	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/integrations/keyring"
	wailsadapter "dotnote/internal/adapters/wails"
	"dotnote/internal/domain"
	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/platform/bootstrap/syncwiring"
	"dotnote/internal/platform/config"
	backups "dotnote/internal/usecases/backups/engine"
	"dotnote/internal/usecases/cleanup"
	"dotnote/internal/usecases/cloudsync"
	"dotnote/internal/usecases/cloudsync/engine"
	mobile "dotnote/mobile"
	"github.com/stretchr/testify/require"
	zalando "github.com/zalando/go-keyring"
)

func imageFixture(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2400, 1600))
	var state uint32 = 1
	for y := 0; y < 1600; y++ {
		for x := 0; x < 2400; x++ {
			state = state*1664525 + 1013904223
			shade := byte(state >> 24)
			img.SetRGBA(x, y, color.RGBA{R: shade, G: shade, B: shade, A: 255})
		}
	}
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	require.LessOrEqual(t, buf.Len(), domain.MaxAttachmentBytes)
	return buf.Bytes()
}

func coreCall(t *testing.T, core *mobile.Core, method string, args any, out any) {
	t.Helper()
	request, err := json.Marshal(args)
	require.NoError(t, err)
	result := core.Call(method, string(request))
	var envelope struct {
		Data    json.RawMessage `json:"data"`
		Code    string          `json:"code"`
		Message string          `json:"message"`
	}
	require.NoError(t, json.Unmarshal([]byte(result), &envelope))
	require.Empty(t, envelope.Code, "%s: %s", method, envelope.Message)
	if out != nil {
		require.NoError(t, json.Unmarshal(envelope.Data, out))
	}
}

func TestRealCoreImageProfiles(t *testing.T) {
	authURL, coreURL := localCore(t)
	zalando.MockInit()
	desktopDir := t.TempDir()
	prepareCloudProfile(t, desktopDir, authURL, coreURL)
	require.NoError(t, keyring.NewNamed("dotnote-cloud", desktopDir).Set("refresh-token", "test-refresh"))
	session := bootstrap.Open(config.Profile{Dir: desktopDir})
	require.NoError(t, session.LockError)
	require.NoError(t, session.RecoveryError)
	identity := syncwiring.NewSession(session.Context.Integrations.CloudAccount)
	service := cloudsync.NewService(session.Context.Repositories.Library, engine.AdaptClient(session.Context.Integrations.CloudStore), syncwiring.NewSecrets(desktopDir, identity), identity, engine.RealClock{}, session.Context.Repositories.Attachments, nil, nil)
	t.Cleanup(func() { closeDesktop(service, session) })
	session.Context.SetSyncEditListener(service.NotifyEdit)
	service.Start()
	syncAPI := wailsadapter.NewCloudSyncAPI(cloudsync.NewUsecases(service))
	libraryAPI := wailsadapter.NewLibraryAPI(session.Context.Usecases.Library)
	started, err := syncAPI.StartSyncSetup()
	require.NoError(t, err)
	require.Equal(t, "new", started.Data.Mode)
	code := started.Data.RecoveryCode
	_, err = syncAPI.ConfirmSyncSetup(wailsadapter.ConfirmSyncSetupRequest{LastGroup: code[strings.LastIndex(code, "-")+1:]})
	require.NoError(t, err)
	original := imageFixture(t)
	id, _, err := session.Context.Repositories.Attachments.Add("photo.png", original)
	require.NoError(t, err)
	body := "![photo](dotnote-asset:" + id + ")"
	_, err = libraryAPI.CreateNote(wailsadapter.CreateNoteRequest{ID: "image-note", Title: "Photo", Body: body, Tags: []string{}, Status: "Active"})
	require.NoError(t, err)
	syncDesktop(t, syncAPI)
	local, err := session.Context.Repositories.Attachments.Read(id)
	require.NoError(t, err)
	require.Equal(t, original, local)
	desktopNote, err := session.Context.Repositories.Library.GetNote(context.Background(), library.GetNoteFilterOptions{ID: "image-note"})
	require.NoError(t, err)
	require.NotNil(t, desktopNote)
	require.Equal(t, body, desktopNote.Body)
	closeDesktop(service, session)

	mobileDir := t.TempDir()
	prepareCloudProfile(t, mobileDir, authURL, coreURL)
	secrets := &profileSecrets{values: map[string]string{}}
	phone, err := mobile.Open(mobileDir, "UTC", secrets, profileEvents{})
	require.NoError(t, err)
	defer phone.Close()
	seedMobileRefresh(t, secrets, mobileDir)
	var setup struct {
		Data struct {
			Mode string `json:"mode"`
		} `json:"data"`
	}
	coreCall(t, phone, "CloudSyncAPI.StartSyncSetup", []any{}, &setup)
	require.Equal(t, "join", setup.Data.Mode)
	coreCall(t, phone, "CloudSyncAPI.JoinSync", []any{map[string]string{"code": code}}, nil)
	coreCall(t, phone, "CloudSyncAPI.SyncNow", []any{}, nil)
	var notes struct {
		Data []struct {
			ID   string `json:"id"`
			Body string `json:"body"`
		} `json:"data"`
	}
	coreCall(t, phone, "LibraryAPI.SearchNotes", []any{map[string]string{"search": "Photo"}}, &notes)
	require.Len(t, notes.Data, 1)
	require.Equal(t, body, notes.Data[0].Body)
	media, err := phone.Media(id)
	require.NoError(t, err)
	require.Equal(t, "image/jpeg", media.Type)
	require.Less(t, len(media.Data), len(original))
	imageConfig, _, err := image.DecodeConfig(bytes.NewReader(media.Data))
	require.NoError(t, err)
	require.Equal(t, 2000, imageConfig.Width)

	repo, err := library.OpenRepository(context.Background(), mobileDir, filepath.Join(mobileDir, "notes.json"))
	require.NoError(t, err)
	defer repo.Close()
	handler := assets.NewMediaHandler(attachments.New(mobileDir), nil)
	handler.UseAliases(func(source string) (string, bool, error) { return repo.AttachmentAlias(context.Background(), source) })
	server := httptest.NewServer(handler)
	defer server.Close()
	response, err := http.Get(server.URL + "/media/" + id)
	require.NoError(t, err)
	defer response.Body.Close()
	require.Equal(t, http.StatusOK, response.StatusCode)
	require.Equal(t, "image/jpeg", response.Header.Get("Content-Type"))
	served, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	require.Equal(t, media.Data, served)
	t.Run("backup-restores-variant", func(t *testing.T) {
		backupPath := filepath.Join(t.TempDir(), "backup.sqlite")
		backup := backups.New(repo, backupfiles.New(), attachments.New(mobileDir))
		require.NoError(t, backup.Create(context.Background(), backupPath, false))
		target := t.TempDir()
		restored, err := library.OpenRepository(context.Background(), target, filepath.Join(target, "notes.json"))
		require.NoError(t, err)
		defer restored.Close()
		files := attachments.New(target)
		restore := backups.New(restored, backupfiles.New(), files)
		_, err = restore.Restore(context.Background(), backupPath, target)
		require.NoError(t, err)
		real, ok, err := restored.AttachmentAlias(context.Background(), id)
		require.NoError(t, err)
		require.True(t, ok)
		got, mime, err := files.ReadMedia(real)
		require.NoError(t, err)
		require.Equal(t, "image/jpeg", mime)
		require.Equal(t, media.Data, got)
		note, err := restored.GetNote(context.Background(), library.GetNoteFilterOptions{ID: "image-note"})
		require.NoError(t, err)
		require.NotNil(t, note)
		require.Equal(t, body, note.Body)
		mediaHandler := assets.NewMediaHandler(files, nil)
		mediaHandler.UseAliases(func(source string) (string, bool, error) {
			return restored.AttachmentAlias(context.Background(), source)
		})
		response := httptest.NewRecorder()
		mediaHandler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/media/"+id, nil))
		require.Equal(t, http.StatusOK, response.Code)
		require.Equal(t, "image/jpeg", response.Header().Get("Content-Type"))
		require.Equal(t, media.Data, response.Body.Bytes())
	})
	coreCall(t, phone, "CloudSyncAPI.SetSyncImageCompression", []any{false}, nil)
	require.NoError(t, repo.Close())
	require.NoError(t, phone.Close())
	session = bootstrap.Open(config.Profile{Dir: desktopDir})
	require.NoError(t, session.LockError)
	identity = syncwiring.NewSession(session.Context.Integrations.CloudAccount)
	service = cloudsync.NewService(session.Context.Repositories.Library, engine.AdaptClient(session.Context.Integrations.CloudStore), syncwiring.NewSecrets(desktopDir, identity), identity, engine.RealClock{}, session.Context.Repositories.Attachments, nil, nil)
	session.Context.SetSyncEditListener(service.NotifyEdit)
	service.Start()
	syncAPI = wailsadapter.NewCloudSyncAPI(cloudsync.NewUsecases(service))
	libraryAPI = wailsadapter.NewLibraryAPI(session.Context.Usecases.Library)
	syncDesktop(t, syncAPI)
	status, err := syncAPI.GetSyncStatus()
	require.NoError(t, err)
	require.False(t, status.Data.CompressImages)
	second := append(append([]byte{}, original...), 0)
	secondID, _, err := session.Context.Repositories.Attachments.Add("second.png", second)
	require.NoError(t, err)
	secondBody := "![second](dotnote-asset:" + secondID + ")"
	_, err = libraryAPI.CreateNote(wailsadapter.CreateNoteRequest{ID: "second-image", Title: "Second", Body: secondBody, Tags: []string{}, Status: "Active"})
	require.NoError(t, err)
	syncDesktop(t, syncAPI)
	closeDesktop(service, session)
	phone, err = mobile.Open(mobileDir, "UTC", secrets, profileEvents{})
	require.NoError(t, err)
	defer phone.Close()
	seedMobileRefresh(t, secrets, mobileDir)
	coreCall(t, phone, "CloudSyncAPI.SyncNow", []any{}, nil)
	secondMedia, err := phone.Media(secondID)
	require.NoError(t, err)
	require.Equal(t, "image/png", secondMedia.Type)
	require.Equal(t, second, secondMedia.Data)
	require.NoError(t, phone.Close())
	changedRepo, err := library.OpenRepository(context.Background(), mobileDir, filepath.Join(mobileDir, "notes.json"))
	require.NoError(t, err)
	require.NoError(t, changedRepo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		note := lib.NoteByID("image-note")
		note.Revisions = []domain.Revision{{Body: note.Body, Title: note.Title, SavedAt: note.UpdatedAt}}
		note.Body = "No image"
		note.UpdatedAt = float64(time.Now().Add(time.Second).UnixMilli())
		return true, nil
	}))
	require.NoError(t, changedRepo.Close())
	phone, err = mobile.Open(mobileDir, "UTC", secrets, profileEvents{})
	require.NoError(t, err)
	defer phone.Close()
	seedMobileRefresh(t, secrets, mobileDir)
	coreCall(t, phone, "CloudSyncAPI.SyncNow", []any{}, nil)
	var unused struct {
		Data cloudsync.UnusedImagesData `json:"data"`
	}
	coreCall(t, phone, "CloudSyncAPI.ListUnusedImages", []any{}, &unused)
	var selected cloudsync.UnusedImage
	for _, item := range unused.Data.Items {
		if item.AttachmentID == id {
			selected = item
		}
	}
	t.Run("unused-mobile-title-and-id", func(t *testing.T) {
		require.NotEmpty(t, selected.EntityID)
		require.Equal(t, id, selected.AttachmentID)
		require.Equal(t, "Photo", selected.NoteTitle)
	})
	require.NoError(t, phone.Close())
	session = bootstrap.Open(config.Profile{Dir: desktopDir})
	require.NoError(t, session.LockError)
	identity = syncwiring.NewSession(session.Context.Integrations.CloudAccount)
	service = cloudsync.NewService(session.Context.Repositories.Library, engine.AdaptClient(session.Context.Integrations.CloudStore), syncwiring.NewSecrets(desktopDir, identity), identity, engine.RealClock{}, session.Context.Repositories.Attachments, nil, nil)
	session.Context.SetSyncEditListener(service.NotifyEdit)
	service.Start()
	syncAPI = wailsadapter.NewCloudSyncAPI(cloudsync.NewUsecases(service))
	syncDesktop(t, syncAPI)
	desktopUnused, err := syncAPI.ListUnusedImages()
	require.NoError(t, err)
	var desktopItem cloudsync.UnusedImage
	for _, item := range desktopUnused.Data.Items {
		if item.AttachmentID == id {
			desktopItem = item
		}
	}
	t.Run("unused-desktop-title-and-id", func(t *testing.T) {
		require.NotEmpty(t, desktopItem.EntityID)
		require.Equal(t, id, desktopItem.AttachmentID)
		require.Equal(t, "Photo", desktopItem.NoteTitle)
	})
	closeDesktop(service, session)
	phone, err = mobile.Open(mobileDir, "UTC", secrets, profileEvents{})
	require.NoError(t, err)
	defer phone.Close()
	seedMobileRefresh(t, secrets, mobileDir)
	if selected.EntityID != "" {
		before := coreUsage(t, coreURL)
		var deleted struct {
			Data cloudsync.DeleteUnusedData `json:"data"`
		}
		coreCall(t, phone, "CloudSyncAPI.DeleteUnusedImages", []any{[]cloudsync.UnusedImageRef{{EntityID: selected.EntityID, Revision: selected.Revision}}}, &deleted)
		t.Run("delete-unused-and-usage", func(t *testing.T) {
			require.Equal(t, 1, deleted.Data.Deleted)
			require.Less(t, coreUsage(t, coreURL), before)
		})
		coreCall(t, phone, "CloudSyncAPI.SyncNow", []any{}, nil)
		after := coreUsage(t, coreURL)
		coreCall(t, phone, "CloudSyncAPI.SyncNow", []any{}, nil)
		t.Run("unused-not-reuploaded", func(t *testing.T) {
			require.Equal(t, after, coreUsage(t, coreURL))
			local, err := library.OpenRepository(context.Background(), mobileDir, filepath.Join(mobileDir, "notes.json"))
			require.NoError(t, err)
			defer local.Close()
			state, err := local.SyncState(context.Background())
			require.NoError(t, err)
			remote, found := coreEntity(t, coreURL, state.LibraryID, selected.EntityID)
			require.True(t, found)
			require.True(t, remote.Deleted)
		})
	}
	coreCall(t, phone, "LibraryAPI.UpdateNoteBody", []any{map[string]string{"id": "second-image", "body": "No second image"}}, nil)
	coreCall(t, phone, "CloudSyncAPI.SyncNow", []any{}, nil)
	unused = struct {
		Data cloudsync.UnusedImagesData `json:"data"`
	}{}
	coreCall(t, phone, "CloudSyncAPI.ListUnusedImages", []any{}, &unused)
	var stale cloudsync.UnusedImage
	for _, item := range unused.Data.Items {
		if item.AttachmentID == secondID {
			stale = item
		}
	}
	if stale.EntityID != "" {
		coreCall(t, phone, "LibraryAPI.UpdateNoteBody", []any{map[string]string{"id": "second-image", "body": secondBody}}, nil)
		coreCall(t, phone, "CloudSyncAPI.SyncNow", []any{}, nil)
		var deleted struct {
			Data cloudsync.DeleteUnusedData `json:"data"`
		}
		coreCall(t, phone, "CloudSyncAPI.DeleteUnusedImages", []any{[]cloudsync.UnusedImageRef{{EntityID: stale.EntityID, Revision: stale.Revision}}}, &deleted)
		t.Run("recited-before-delete", func(t *testing.T) {
			require.Zero(t, deleted.Data.Deleted)
			got, err := phone.Media(secondID)
			require.NoError(t, err)
			require.Equal(t, second, got.Data)
		})
	} else {
		t.Error("second image was not reported unused")
	}
	coreCall(t, phone, "LibraryAPI.UpdateNoteBody", []any{map[string]string{"id": "second-image", "body": "Unused again"}}, nil)
	coreCall(t, phone, "CloudSyncAPI.SyncNow", []any{}, nil)
	unused = struct {
		Data cloudsync.UnusedImagesData `json:"data"`
	}{}
	coreCall(t, phone, "CloudSyncAPI.ListUnusedImages", []any{}, &unused)
	stale = cloudsync.UnusedImage{}
	for _, item := range unused.Data.Items {
		if item.AttachmentID == secondID {
			stale = item
		}
	}
	if stale.EntityID != "" {
		coreCall(t, phone, "LibraryAPI.UpdateNoteBody", []any{map[string]string{"id": "second-image", "body": secondBody}}, nil)
		var result struct {
			Data cloudsync.DeleteUnusedData `json:"data"`
		}
		coreCall(t, phone, "CloudSyncAPI.DeleteUnusedImages", []any{[]cloudsync.UnusedImageRef{{EntityID: stale.EntityID, Revision: stale.Revision}}}, &result)
		coreCall(t, phone, "CloudSyncAPI.SyncNow", []any{}, nil)
		t.Run("recited-without-sync-before-delete", func(t *testing.T) {
			local, err := library.OpenRepository(context.Background(), mobileDir, filepath.Join(mobileDir, "notes.json"))
			require.NoError(t, err)
			defer local.Close()
			state, err := local.SyncState(context.Background())
			require.NoError(t, err)
			remote, found := coreEntity(t, coreURL, state.LibraryID, stale.EntityID)
			require.True(t, found)
			require.False(t, remote.Deleted)
			got, err := phone.Media(secondID)
			require.NoError(t, err)
			require.Equal(t, second, got.Data)
		})
	} else {
		t.Error("second image not reported unused for unsynced recitation")
	}
	require.NoError(t, phone.Close())
	t.Run("local-alias-29-and-31-days", func(t *testing.T) {
		localRepo, err := library.OpenRepository(context.Background(), mobileDir, filepath.Join(mobileDir, "notes.json"))
		require.NoError(t, err)
		defer localRepo.Close()
		stored, ok, err := localRepo.AttachmentAlias(context.Background(), id)
		require.NoError(t, err)
		require.True(t, ok)
		path := filepath.Join(mobileDir, "attachments", stored)
		now := time.Now()
		old := now.Add(-90 * 24 * time.Hour)
		require.NoError(t, os.Chtimes(path, old, old))
		files := attachments.New(mobileDir)
		backup := backups.New(localRepo, backupfiles.New(), files)
		cleaner := cleanup.New(localRepo, files, backup, nil, func() time.Time { return now })
		require.NoError(t, cleaner.CleanAttachments(context.Background()))
		now = now.Add(60 * 24 * time.Hour)
		require.NoError(t, cleaner.CleanAttachments(context.Background()))
		require.True(t, files.Has(stored), "a revision still shows the image")
		require.NoError(t, localRepo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
			lib.NoteByID("image-note").Revisions = nil
			return true, nil
		}))
		require.NoError(t, cleaner.CleanAttachments(context.Background()))
		now = now.Add(29 * 24 * time.Hour)
		require.NoError(t, cleaner.CleanAttachments(context.Background()))
		require.True(t, files.Has(stored))
		_, ok, err = localRepo.AttachmentAlias(context.Background(), id)
		require.NoError(t, err)
		require.True(t, ok)
		now = now.Add(2 * 24 * time.Hour)
		require.NoError(t, cleaner.CleanAttachments(context.Background()))
		require.False(t, files.Has(stored))
		_, ok, err = localRepo.AttachmentAlias(context.Background(), id)
		require.NoError(t, err)
		require.False(t, ok)
	})
	legacyOK := t.Run("legacy-core-404", func(t *testing.T) {
		upstream, err := url.Parse(coreURL)
		require.NoError(t, err)
		reverse := httputil.NewSingleHostReverseProxy(upstream)
		var unavailable atomic.Int64
		proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/sync/preferences" || strings.HasPrefix(r.URL.Path, "/sync/unused") {
				unavailable.Add(1)
				http.NotFound(w, r)
				return
			}
			reverse.ServeHTTP(w, r)
		}))
		defer proxy.Close()
		prepareCloudProfile(t, mobileDir, authURL, proxy.URL)
		legacy, err := mobile.Open(mobileDir, "UTC", secrets, profileEvents{})
		require.NoError(t, err)
		defer legacy.Close()
		seedMobileRefresh(t, secrets, mobileDir)
		coreCall(t, legacy, "CloudSyncAPI.SetSyncImageCompression", []any{false}, nil)
		coreCall(t, legacy, "LibraryAPI.CreateNote", []any{map[string]any{"id": "legacy-note", "title": "Legacy route sync", "body": "Offline-compatible", "tags": []string{}, "status": "Active"}}, nil)
		coreCall(t, legacy, "CloudSyncAPI.SyncNow", []any{}, nil)
		require.GreaterOrEqual(t, unavailable.Load(), int64(2))
		got, err := legacy.Media(secondID)
		require.NoError(t, err)
		require.Equal(t, second, got.Data)
	})
	if legacyOK {
		t.Run("legacy-core-note-arrives-on-desktop", func(t *testing.T) {
			session = bootstrap.Open(config.Profile{Dir: desktopDir})
			require.NoError(t, session.LockError)
			identity = syncwiring.NewSession(session.Context.Integrations.CloudAccount)
			service = cloudsync.NewService(session.Context.Repositories.Library, engine.AdaptClient(session.Context.Integrations.CloudStore), syncwiring.NewSecrets(desktopDir, identity), identity, engine.RealClock{}, session.Context.Repositories.Attachments, nil, nil)
			session.Context.SetSyncEditListener(service.NotifyEdit)
			service.Start()
			defer closeDesktop(service, session)
			syncDesktop(t, wailsadapter.NewCloudSyncAPI(cloudsync.NewUsecases(service)))
			requireNote(t, wailsadapter.NewLibraryAPI(session.Context.Usecases.Library), "Legacy route sync")
		})
	}
}
