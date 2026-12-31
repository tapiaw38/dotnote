package library_test

import (
	"bytes"
	"context"
	"database/sql"
	"dotnote/internal/adapters/datasources/repositories"
	"dotnote/internal/platform/appcontext"
	backupusecases "dotnote/internal/usecases/backups"
	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/library/librarytest"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	attachmentstore "dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/datasources/backupfiles"
	foldersyncstore "dotnote/internal/adapters/datasources/foldersync"
	"dotnote/internal/adapters/datasources/gitrepo"
	"dotnote/internal/adapters/datasources/markdownio"
	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/httpapi"
	"dotnote/internal/domain"
	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/platform/config"
	backups "dotnote/internal/usecases/backups/engine"
	"dotnote/internal/usecases/foldersync/engine"
	"dotnote/internal/usecases/libraryio"

	_ "modernc.org/sqlite"
)

func newCanonicalProfile(t *testing.T) (string, librarytest.Legacy, *librarytest.Service, string) {
	t.Helper()
	profile := t.TempDir()
	notesPath := filepath.Join(profile, "notes.json")
	repo, err := librarytest.OpenLegacy(profile, notesPath)
	if err != nil {
		t.Fatal(err)
	}
	root := "root"
	lib := &domain.Library{Notebooks: []domain.Notebook{{ID: root, Name: "Notes"}}, Notes: []domain.Note{{ID: "n1", NotebookID: &root, Title: "One", Body: "body", Tags: []string{"tag"}, Status: "Active", UpdatedAt: 1}}}
	if err := repo.Initialize(lib); err != nil {
		t.Fatal(err)
	}
	svc := librarytest.New(repo.Repo)
	return profile, repo, svc, root
}

func TestBackupsFolderSyncImportExportAndHTTPUseCanonicalSnapshots(t *testing.T) {
	profile, repo, svc, root := newCanonicalProfile(t)
	defer repo.Close()
	if _, err := os.Stat(filepath.Join(profile, "notes.json")); !os.IsNotExist(err) {
		t.Fatal("canonical profile unexpectedly created notes.json")
	}
	fileStore := backupfiles.New()
	backupSvc := backups.New(repo.Repo, fileStore, attachmentstore.New(profile))

	bundle := filepath.Join(t.TempDir(), "backup.json")
	if err := backupSvc.Create(context.Background(), bundle, true); err != nil {
		t.Fatal(err)
	}
	if err := svc.UpdateNoteBody("n1", "changed"); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(mustLoad(t, repo)); err != nil {
		t.Fatal(err)
	}
	if _, err := backupSvc.Restore(context.Background(), bundle, profile); err != nil {
		t.Fatal(err)
	}
	lib := mustLoad(t, repo)
	if lib.Notes[0].Body != "body" {
		t.Fatalf("backup restore did not revert snapshot: %q", lib.Notes[0].Body)
	}

	dest := t.TempDir()
	auto := backups.NewAutomatic(profile, backupSvc, fileStore, 10*time.Millisecond)
	if state, err := auto.Apply(dest); err != nil || !state.Enabled {
		t.Fatalf("automatic apply state=%+v err=%v", state, err)
	}
	if err := svc.UpdateNoteBody("n1", "auto changed"); err != nil {
		t.Fatal(err)
	}
	auto.Changed()
	auto.Flush()
	if state := auto.Get(); state.LastSaved == nil || state.Problem != "" || state.File == nil {
		t.Fatalf("automatic backup status=%+v", state)
	}
	if _, err := os.Stat(filepath.Join(dest, "Dotnote Backup", "data", "library.sqlite")); err != nil {
		t.Fatal("automatic backup missing")
	}
	if _, err := os.Stat(filepath.Join(profile, "notes.json")); !os.IsNotExist(err) {
		t.Fatal("automatic backup created parallel notes.json")
	}

	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "Plan.md"), []byte("from folder"), 0o600); err != nil {
		t.Fatal(err)
	}
	syncSvc := engine.New(svc.Repository, markdownio.NewScanner(), foldersyncstore.New(profile), gitrepo.Reader{})
	if _, err := syncSvc.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "Plan.md"), []byte("external edit"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := syncSvc.SyncNow(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(profile, "notes.json")); !os.IsNotExist(err) {
		t.Fatal("folder sync created parallel notes.json")
	}
	found := false
	for _, note := range mustLoad(t, repo).Notes {
		if note.Title == "Plan" && note.Body == "external edit" {
			found = true
		}
	}
	if !found {
		t.Fatal("folder sync did not persist external edit in SQLite")
	}

	source := filepath.Join(t.TempDir(), "Imported.md")
	_ = os.WriteFile(source, []byte("# Imported\n\nbody"), 0o600)
	transfers := libraryio.NewUsecases(appcontext.NewFactory(&repositories.Repositories{Library: svc.Repository, Scanner: markdownio.NewScanner(), Exporter: markdownio.NewExporter(attachmentstore.New(profile))}, nil, appcontext.Config{}))
	imported, appErr := transfers.ImportMarkdownFile.Execute(context.Background(), libraryio.ImportMarkdownFileInput{Path: source, NotebookID: &root})
	if appErr != nil {
		t.Fatal(appErr)
	}
	out := filepath.Join(t.TempDir(), "exported.md")
	if res, appErr := transfers.ExportMarkdownFile.Execute(context.Background(), libraryio.ExportMarkdownFileInput{Path: out, NoteID: imported.Data}); appErr != nil || res.Data.Count != 1 {
		t.Fatalf("export markdown=%+v err=%v", res, appErr)
	}
	if _, err := os.Stat(filepath.Join(profile, "notes.json")); !os.IsNotExist(err) {
		t.Fatal("markdown import/export created notes.json")
	}

	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	server := httpapi.NewServer()
	server.SetHandler(httpapi.NewRouter(server, svc.Usecases))
	server.SetToken("token")
	if err := server.Start(port); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = server.Stop() }()
	body := `{"notebookId":"root","title":"From HTTP","body":"api body"}`
	req, _ := http.NewRequest("POST", "http://"+server.Address()+"/notes", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer token")
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("HTTP create status=%d body=%s", resp.StatusCode, raw)
	}
	if _, err := os.Stat(filepath.Join(profile, "notes.json")); !os.IsNotExist(err) {
		t.Fatal("HTTP API created notes.json")
	}
	afterClose := repo
	_ = afterClose.Close()
	reopened, err := librarytest.OpenLegacy(profile, filepath.Join(profile, "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	found = false
	for _, note := range mustLoad(t, reopened).Notes {
		if note.Title == "From HTTP" {
			found = true
		}
	}
	if !found {
		t.Fatal("HTTP API change did not persist in SQLite after restart")
	}
}

func mustLoad(t *testing.T, repo librarytest.Legacy) *domain.Library {
	t.Helper()
	lib, err := repo.Load()
	if err != nil {
		t.Fatal(err)
	}
	return lib
}

func TestCanonicalDatabaseFailureBlocksWritesWithoutJSONFallback(t *testing.T) {
	profile := t.TempDir()
	source := []byte(`{"notebooks":[{"id":"b","name":"B","parentId":null}],"notes":[{"id":"n","notebookId":"b","title":"Source","body":"x","tags":[],"status":"Active","updatedAt":1}]}`)
	notesPath := filepath.Join(profile, "notes.json")
	if err := os.WriteFile(notesPath, source, 0o600); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(profile, "library.sqlite")
	corrupt := []byte("this is not a sqlite database")
	if err := os.WriteFile(dbPath, corrupt, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := librarytest.OpenLegacy(profile, notesPath); err == nil {
		t.Fatal("corrupt canonical database opened")
	}
	if data, _ := os.ReadFile(notesPath); !reflect.DeepEqual(data, source) {
		t.Fatal("corrupt DB handling modified notes.json")
	}
	if data, _ := os.ReadFile(dbPath); !reflect.DeepEqual(data, corrupt) {
		t.Fatal("corrupt DB was overwritten")
	}
	blocked := librarytest.Legacy{Repo: libraryrepo.Blocked(errorsNew("canonical database unavailable"))}
	if err := blocked.Save(&domain.Library{}); err == nil {
		t.Fatal("blocked repo accepted save")
	}
	if _, err := blocked.Load(); err == nil {
		t.Fatal("blocked repo allowed load")
	}
	ctx := bootstrap.New(config.Profile{Dir: profile})
	t.Cleanup(func() { _ = ctx.Close() })
	if _, err := testLibrary(ctx).LoadLibrary(); err == nil {
		t.Fatal("appcontext library allowed load with corrupt DB")
	}
	if err := testLibrary(ctx).UpdateNoteBody("n", "write"); err == nil {
		t.Fatal("appcontext library allowed write with corrupt DB")
	}
	if data, _ := os.ReadFile(notesPath); !reflect.DeepEqual(data, source) {
		t.Fatal("blocked writes fell back to notes.json")
	}

	roProfile, roRepo, roSvc, _ := newCanonicalProfile(t)
	roRepo.Close()
	roDB := filepath.Join(roProfile, "library.sqlite")
	if err := os.Chmod(roDB, 0o400); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(roProfile, 0o500); err != nil {
		t.Fatal(err)
	}
	reopened, openErr := librarytest.OpenLegacy(roProfile, filepath.Join(roProfile, "notes.json"))
	if openErr == nil {
		defer reopened.Close()
		roRepo2 := reopened
		svc2 := librarytest.New(roRepo2.Repo)
		if err := svc2.UpdateNoteBody("n1", "should fail"); err == nil {
			t.Fatal("read-only canonical DB accepted write")
		}
	}
	_ = os.Chmod(roProfile, 0o700)
	_ = os.Chmod(roDB, 0o600)
	if _, err := os.Stat(filepath.Join(roProfile, "notes.json")); !os.IsNotExist(err) {
		t.Fatal("read-only DB failure created parallel notes.json")
	}
	_ = roSvc

	upProfile, upRepo, _, _ := newCanonicalProfile(t)
	upRepo.Close()
	upDB := filepath.Join(upProfile, "library.sqlite")
	upNotes := filepath.Join(upProfile, "notes.json")
	sourceBytes := []byte(`{"notebooks":[],"notes":[]}`)
	_ = os.WriteFile(upNotes, sourceBytes, 0o600)
	rawDB, _ := os.ReadFile(upDB)
	if len(rawDB) == 0 {
		t.Fatal("missing canonical DB")
	}
	rawConn, err := sql.Open("sqlite", upDB)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rawConn.Exec(`UPDATE meta SET value='1' WHERE key='schema_version'`); err != nil {
		t.Fatal(err)
	}
	rawConn.Close()
	beforeDB, _ := os.ReadFile(upDB)
	_ = os.Chmod(upDB, 0o400)
	_ = os.Chmod(upProfile, 0o500)
	if _, err := librarytest.OpenLegacy(upProfile, upNotes); err == nil {
		_ = os.Chmod(upProfile, 0o700)
		_ = os.Chmod(upDB, 0o600)
		t.Log("schema upgrade unexpectedly succeeded in read-only test environment")
	} else {
		afterDB, _ := os.ReadFile(upDB)
		if !reflect.DeepEqual(beforeDB, afterDB) {
			t.Fatal("failed schema upgrade modified database")
		}
		if data, _ := os.ReadFile(upNotes); !reflect.DeepEqual(data, sourceBytes) {
			t.Fatal("failed schema upgrade modified migration source")
		}
	}
	_ = os.Chmod(upProfile, 0o700)
	_ = os.Chmod(upDB, 0o600)
}

func errorsNew(s string) error { return &simpleError{s} }

type simpleError struct{ s string }

func (e *simpleError) Error() string { return e.s }

var _ = strings.Contains
var _ = json.Marshal

func TestArchivedNotesJSONIgnoredAfterMigrationAndRestore(t *testing.T) {
	profile := t.TempDir()
	notesPath := filepath.Join(profile, "notes.json")
	original, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "testdata", "library", "full.json"))
	if err != nil {
		t.Fatal(err)
	}
	original = bytes.ReplaceAll(original, []byte("dotnote-asset:"), []byte("https://example.invalid/"))
	if err := os.WriteFile(notesPath, original, 0o600); err != nil {
		t.Fatal(err)
	}
	repo, err := librarytest.OpenLegacy(profile, notesPath)
	if err != nil {
		t.Fatal(err)
	}
	backup := filepath.Join(t.TempDir(), "backup.sqlite")
	backupsSvc := backups.New(repo.Repo, backupfiles.New(), nil)
	if err := backupsSvc.Create(context.Background(), backup, true); err != nil {
		t.Fatal(err)
	}
	lib, _ := repo.Load()
	lib.Notes[0].Title = "Changed in SQLite"
	if err := repo.Save(lib); err != nil {
		t.Fatal(err)
	}
	if _, err := backupsSvc.Restore(context.Background(), backup, profile); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(notesPath); string(data) != string(original) {
		t.Fatal("backup/restore modified archived notes.json")
	}
	stale := []byte(`{"notebooks":[],"notes":[{"id":"stale","title":"Stale","body":"x","tags":[],"status":"Active","updatedAt":1}]}`)
	if err := os.WriteFile(notesPath, stale, 0o600); err != nil {
		t.Fatal(err)
	}
	repo.Close()
	reopened, err := librarytest.OpenLegacy(profile, notesPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	loaded, err := reopened.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, note := range loaded.Notes {
		if note.ID == "stale" {
			t.Fatal("stale archived JSON was consulted after migration")
		}
	}
	if data, _ := os.ReadFile(notesPath); string(data) != string(stale) {
		t.Fatal("reopen touched archived notes.json")
	}
	reopened.Close()
	_ = os.WriteFile(filepath.Join(profile, "library.sqlite"), []byte("corrupt"), 0o600)
	ctx := bootstrap.New(config.Profile{Dir: profile})
	t.Cleanup(func() { _ = ctx.Close() })
	if _, err := testLibrary(ctx).LoadLibrary(); err == nil {
		t.Fatal("corrupt DB did not surface an error")
	}
	if _, err := ctx.Usecases.Backups.RestoreBackup.Execute(context.Background(), backupusecases.RestoreBackupInput{Path: backup}); err != nil {
		t.Fatalf("recovery restore through app context failed: %v", err)
	}
	recovered, err := testLibrary(ctx).LoadLibrary()
	if err != nil || len(recovered.Notes) == 0 {
		t.Fatalf("canonical library unavailable after restore: %v", err)
	}
	if data, _ := os.ReadFile(notesPath); string(data) != string(stale) {
		t.Fatal("recovery restore rewrote archived notes.json")
	}
	if _, err := testLibrary(ctx).SearchNotes(library.SearchNotesInput{Search: "release"}); err != nil {
		t.Fatal(err)
	}
}
