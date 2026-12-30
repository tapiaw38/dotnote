package engine_test

import (
	"os"
	"path/filepath"
	"testing"

	foldersyncstore "dotnote/internal/adapters/datasources/foldersync"
	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/adapters/datasources/markdownio"
	"dotnote/internal/domain"
	"dotnote/internal/usecases/foldersync/engine"
	"dotnote/internal/usecases/library/librarytest"
)

func setup(t *testing.T, readers ...engine.BranchReader) (*engine.Service, *librarytest.Service, string, string) {
	t.Helper()
	profile := t.TempDir()
	folder := filepath.Join(t.TempDir(), "notes")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	root := "root"
	lib := &domain.Library{Notebooks: []domain.Notebook{{ID: root, Name: "Notes"}}, Notes: []domain.Note{}}
	raw, _ := libraryformat.MarshalLibrary(lib)
	repo := librarytest.OpenStore(t, profile)
	if err := repo.Seed(raw); err != nil {
		t.Fatal(err)
	}
	reader := engine.BranchReader(fakeBranchReader{})
	if len(readers) > 0 {
		reader = readers[0]
	}
	s := engine.New(repo, markdownio.NewScanner(), foldersyncstore.New(profile), reader)
	return s, librarytest.New(repo), folder, root
}
func TestExternalAndLocalEditsAndNonDestructiveDelete(t *testing.T) {
	s, libsvc, folder, root := setup(t)
	file := filepath.Join(folder, "Plan.md")
	if err := os.WriteFile(file, []byte("one"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	lib, err := libsvc.LoadLibrary()
	if err != nil {
		t.Fatal(err)
	}
	note := lib.Notes[0]
	if note.Body != "one" {
		t.Fatalf("import: %q", note.Body)
	}
	if err = os.WriteFile(file, []byte("two"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = s.SyncNow(); err != nil {
		t.Fatal(err)
	}
	lib, _ = libsvc.LoadLibrary()
	if lib.Notes[0].Body != "two" {
		t.Fatal("external edit not imported")
	}
	lib.Notes[0].Body = "three"
	if err = libsvc.UpdateLibrary(func(dst *domain.Library) error { *dst = *lib; return nil }); err != nil {
		t.Fatal(err)
	}
	if err = s.SyncNow(); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(file)
	if string(b) != "three" {
		t.Fatalf("local edit not written: %q", b)
	}
	if err = os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err = s.SyncNow(); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("a file removed outside Dotnote was written again")
	}
	lib, _ = libsvc.LoadLibrary()
	if len(lib.Notes) != 1 || lib.Notes[0].DeletedAt != nil || lib.Notes[0].Body != "three" {
		t.Fatalf("external deletion mirrored: %+v", lib.Notes)
	}
}
func TestConflictPreservesBothVersions(t *testing.T) {
	s, libsvc, folder, root := setup(t)
	file := filepath.Join(folder, "Plan.md")
	_ = os.WriteFile(file, []byte("base"), 0600)
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	lib, _ := libsvc.LoadLibrary()
	lib.Notes[0].Body = "local"
	_ = libsvc.UpdateLibrary(func(dst *domain.Library) error { *dst = *lib; return nil })
	_ = os.WriteFile(file, []byte("external"), 0600)
	if err := s.SyncNow(); err != nil {
		t.Fatal(err)
	}
	lib, _ = libsvc.LoadLibrary()
	b, _ := os.ReadFile(file)
	if lib.Notes[0].Body != "local" || string(b) != "external" || s.Status()[0].Conflicts != 1 {
		t.Fatalf("local=%q external=%q conflicts=%d", lib.Notes[0].Body, b, s.Status()[0].Conflicts)
	}
}
func TestSyncNowImportsMarkdownAddedAfterEnable(t *testing.T) {
	s, libsvc, folder, root := setup(t)
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	added := filepath.Join(folder, "c.md")
	if err := os.WriteFile(added, []byte("new external note"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.SyncNow(); err != nil {
		t.Fatal(err)
	}
	lib, err := libsvc.LoadLibrary()
	if err != nil {
		t.Fatal(err)
	}
	if len(lib.Notes) != 1 || lib.Notes[0].Title != "c" || lib.Notes[0].Body != "new external note" {
		t.Fatalf("new Markdown file not imported: %+v", lib.Notes)
	}
}

func TestMissingFolderDoesNotBlockOtherBinding(t *testing.T) {
	s, lib, missing, root := setup(t)
	if err := lib.UpdateLibrary(func(data *domain.Library) error {
		data.Notebooks = append(data.Notebooks, domain.Notebook{ID: "other", Name: "Other"})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	valid := t.TempDir()
	if _, err := s.Enable(missing, root, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Enable(valid, "other", nil); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(missing); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(valid, "Updated.md")
	if err := os.WriteFile(file, []byte("from folder"), 0600); err != nil {
		t.Fatal(err)
	}
	imports := 0
	s.SetImportListener(func() { imports++ })
	if err := s.SyncNow(); err == nil {
		t.Fatal("missing folder error was lost")
	}
	data, err := lib.LoadLibrary()
	if err != nil || len(data.Notes) != 1 || data.Notes[0].Body != "from folder" || imports != 1 {
		t.Fatalf("healthy binding did not import and notify: imports=%d, err=%v", imports, err)
	}
	status := s.Status()
	if status[0].LastError == "" || status[1].LastError != "" || len(status[1].Files) != 1 {
		t.Fatalf("unexpected sync status: %+v", status)
	}
	if err := lib.UpdateNoteBody(data.Notes[0].ID, "from Dotnote"); err != nil {
		t.Fatal(err)
	}
	_ = s.SyncNow()
	body, err := os.ReadFile(file)
	if err != nil || string(body) != "from Dotnote" || imports != 1 {
		t.Fatalf("healthy binding did not export: body=%q imports=%d err=%v", body, imports, err)
	}
	if err := os.Mkdir(missing, 0700); err != nil {
		t.Fatal(err)
	}
	if err := s.SyncNow(); err != nil || s.Status()[0].LastError != "" {
		t.Fatalf("restored folder did not recover: %v", err)
	}
}

func TestDisableStopsSync(t *testing.T) {
	s, _, folder, root := setup(t)
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Disable(root); err != nil {
		t.Fatal(err)
	}
	if len(s.Status()) != 0 {
		t.Fatal("binding remains")
	}
}
