package library_test

import (
	"database/sql"
	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/library/librarytest"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/domain"
	"dotnote/internal/platform/search"
)

func ptrString(v string) *string { return &v }

func testLibraryRaw(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "testdata", "library", "full.json"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestCanonicalCRUDTransactionsAndReopen(t *testing.T) {
	profile := t.TempDir()
	notesPath := filepath.Join(profile, "notes.json")
	repo, err := openTest(profile, notesPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Initialize(templates.StarterLibrary()); err != nil {
		t.Fatal(err)
	}
	svc := librarytest.New(repo.Repo)
	lib, err := svc.LoadLibrary()
	if err != nil || len(lib.Notes) == 0 {
		t.Fatalf("initial load: %+v err=%v", lib, err)
	}
	notebookID := lib.Notebooks[0].ID
	if err := svc.CreateNote(domain.Note{ID: "n-canon", NotebookID: &notebookID, Title: "Canonical", Body: "v1", Tags: []string{}, Status: "Active"}); err != nil {
		t.Fatal(err)
	}
	if err := svc.CreateNote(domain.Note{ID: "n-canon2", NotebookID: &notebookID, Title: "Second", Body: "x", Tags: []string{}, Status: "Active"}); err != nil {
		t.Fatal(err)
	}
	if err := svc.UpdateNoteBody("n-canon", "v2"); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetNoteTags("n-canon", []string{"one", "two"}); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetStatus("n-canon", "Completed"); err != nil {
		t.Fatal(err)
	}
	if err := svc.TrashNote("n-canon2"); err != nil {
		t.Fatal(err)
	}
	var noteRows, revRows, tagRows, ftsRows, countRows int
	_ = repo.DB.QueryRow(`SELECT COUNT(*) FROM notes`).Scan(&noteRows)
	_ = repo.DB.QueryRow(`SELECT COUNT(*) FROM revisions`).Scan(&revRows)
	_ = repo.DB.QueryRow(`SELECT COUNT(*) FROM tags`).Scan(&tagRows)
	_ = repo.DB.QueryRow(`SELECT COUNT(*) FROM notes_fts`).Scan(&ftsRows)
	_ = repo.DB.QueryRow(`SELECT COUNT(*) FROM counts`).Scan(&countRows)
	if noteRows < 5 || revRows == 0 || tagRows < 2 || ftsRows != noteRows || countRows == 0 {
		t.Fatalf("canonical rows notes=%d rev=%d tags=%d fts=%d counts=%d", noteRows, revRows, tagRows, ftsRows, countRows)
	}
	if _, err := os.Stat(notesPath); !os.IsNotExist(err) {
		t.Fatal("fresh canonical profile wrote notes.json")
	}
	if _, err := os.Stat(filepath.Join(profile, "library.sqlite")); err != nil {
		t.Fatal("library.sqlite missing")
	}
	repo.Close()
	reopened, err := openTest(profile, notesPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	loaded, err := reopened.Load()
	if err != nil {
		t.Fatal(err)
	}
	var found *domain.Note
	for i := range loaded.Notes {
		if loaded.Notes[i].ID == "n-canon" {
			found = &loaded.Notes[i]
		}
	}
	if found == nil || found.Body != "v2" || found.Status != "Completed" || len(found.Tags) != 2 || len(found.Revisions) == 0 {
		t.Fatalf("reopened note = %+v", found)
	}
	trashed := false
	for _, n := range loaded.Notes {
		if n.ID == "n-canon2" && n.DeletedAt != nil {
			trashed = true
		}
	}
	if !trashed {
		t.Fatal("trash state not persisted")
	}
}

func TestMigrationValidJSONBackupTransactionAndIdempotency(t *testing.T) {
	profile := t.TempDir()
	notesPath := filepath.Join(profile, "notes.json")
	source := testLibraryRaw(t)
	if err := os.WriteFile(notesPath, source, 0o600); err != nil {
		t.Fatal(err)
	}
	repo, err := openTest(profile, notesPath)
	if err != nil {
		t.Fatal(err)
	}
	afterSource, err := os.ReadFile(notesPath)
	if err != nil || !reflect.DeepEqual(afterSource, source) {
		t.Fatal("migration modified source notes.json")
	}
	backups, err := filepath.Glob(filepath.Join(profile, "backups", "notes-*.json"))
	if err != nil || len(backups) != 1 {
		t.Fatalf("timestamped backup missing: %v %v", backups, err)
	}
	backupData, _ := os.ReadFile(backups[0])
	if !reflect.DeepEqual(backupData, source) {
		t.Fatal("migration backup differs from source")
	}
	exported, err := repo.ReadRaw()
	if err != nil {
		t.Fatal(err)
	}
	if err := libraryformat.ValidateJSON(exported); err != nil {
		t.Fatal(err)
	}
	var want, got map[string]any
	_ = json.Unmarshal(source, &want)
	_ = json.Unmarshal(exported, &got)
	if !reflect.DeepEqual(want, got) {
		t.Fatalf("migration lost data\nwant keys=%v got keys=%v", keys(want), keys(got))
	}
	lib, err := repo.Load()
	if err != nil || len(lib.Notes) == 0 || len(lib.Notebooks) == 0 {
		t.Fatalf("migrated load=%+v err=%v", lib, err)
	}
	for _, note := range lib.Notes {
		if note.ID == "a0000000-0000-4000-8000-000000000001" {
			if len(note.Revisions) == 0 {
				t.Fatal("revisions not migrated")
			}
		}
	}
	var schema string
	_ = repo.DB.QueryRow(`SELECT value FROM meta WHERE key='schema_version'`).Scan(&schema)
	if schema != libraryrepo.SchemaVersion {
		t.Fatalf("schema version=%q", schema)
	}
	var migrated string
	_ = repo.DB.QueryRow(`SELECT value FROM meta WHERE key='migrated_from_json'`).Scan(&migrated)
	if migrated != "true" {
		t.Fatal("migration marker missing")
	}
	repo.Close()
	if err := os.WriteFile(notesPath, []byte(`{"notebooks":[],"notes":[{"id":"bad-file"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	reopened, err := openTest(profile, notesPath)
	if err != nil {
		t.Fatalf("existing database should open without re-reading stale JSON: %v", err)
	}
	defer reopened.Close()
	loaded, _ := reopened.Load()
	for _, note := range loaded.Notes {
		if note.ID == "bad-file" {
			t.Fatal("stale notes.json was reimported into existing database")
		}
	}
	if len(loaded.Notes) != len(lib.Notes) {
		t.Fatalf("existing database changed: %d vs %d", len(loaded.Notes), len(lib.Notes))
	}
}

func keys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestInvalidSourceMigrationAbortsWithoutTouchingSourceOrMarkingMigrated(t *testing.T) {
	profile := t.TempDir()
	notesPath := filepath.Join(profile, "notes.json")
	invalid := []byte(`{"notebooks":[{"id":"b","name":"B","parentId":null}],"notes":[{"id":"n"}]}`)
	if err := os.WriteFile(notesPath, invalid, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := openTest(profile, notesPath); err == nil {
		t.Fatal("invalid source accepted")
	}
	after, _ := os.ReadFile(notesPath)
	if !reflect.DeepEqual(after, invalid) {
		t.Fatal("invalid source was modified")
	}
	if _, err := os.Stat(filepath.Join(profile, "library.sqlite")); !os.IsNotExist(err) {
		t.Fatal("database was created for invalid source")
	}
	source := testLibraryRaw(t)
	if err := os.WriteFile(notesPath, source, 0o600); err != nil {
		t.Fatal(err)
	}
	repo, err := openTest(profile, notesPath)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	lib, err := repo.Load()
	if err != nil || len(lib.Notes) == 0 {
		t.Fatalf("retry migration failed: %+v err=%v", lib, err)
	}
}

func TestSchemaUpgradeAndUnsupportedFailureLeaveDatabaseIntact(t *testing.T) {
	profile := t.TempDir()
	notesPath := filepath.Join(profile, "notes.json")
	repo, err := openTest(profile, notesPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Initialize(templates.StarterLibrary()); err != nil {
		t.Fatal(err)
	}
	before, _ := repo.Load()
	if _, err := repo.DB.Exec(`UPDATE meta SET value='1' WHERE key='schema_version'`); err != nil {
		t.Fatal(err)
	}
	repo.Close()
	upgraded, err := openTest(profile, notesPath)
	if err != nil {
		t.Fatalf("supported upgrade failed: %v", err)
	}
	after, err := upgraded.Load()
	if err != nil || len(after.Notes) != len(before.Notes) || len(after.Notebooks) != len(before.Notebooks) {
		t.Fatalf("upgrade lost data: %+v %v", after, err)
	}
	var version string
	_ = upgraded.DB.QueryRow(`SELECT value FROM meta WHERE key='schema_version'`).Scan(&version)
	if version != libraryrepo.SchemaVersion {
		t.Fatalf("upgrade did not set version: %q", version)
	}
	upgraded.Close()
	dbRaw, _ := os.OpenFile(filepath.Join(profile, "library.sqlite"), os.O_RDWR, 0o600)
	_ = dbRaw.Close()
	tmp, err := openTest(profile, notesPath)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = tmp.DB.Exec(`UPDATE meta SET value='999' WHERE key='schema_version'`)
	tmp.Close()
	if _, err := openTest(profile, notesPath); err == nil {
		t.Fatal("unsupported newer schema accepted")
	}
	blocked := librarytest.Legacy{Repo: libraryrepo.Blocked(errors.New("canonical failure"))}
	if err := blocked.Save(&domain.Library{}); err == nil {
		t.Fatal("blocked repository accepted write")
	}
	if _, err := blocked.ReadRaw(); err == nil {
		t.Fatal("blocked repository returned snapshot")
	}
}

func TestJSONSnapshotExportAndTransactionalImport(t *testing.T) {
	profile := t.TempDir()
	notesPath := filepath.Join(profile, "notes.json")
	repo, err := openTest(profile, notesPath)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	if err := repo.Initialize(templates.StarterLibrary()); err != nil {
		t.Fatal(err)
	}
	lib, _ := repo.Load()
	lib.Notes[0].Title = "Updated title"
	if err := repo.Save(lib); err != nil {
		t.Fatal(err)
	}
	snapshot, err := repo.ReadRaw()
	if err != nil {
		t.Fatal(err)
	}
	if err := libraryformat.ValidateJSON(snapshot); err != nil {
		t.Fatal(err)
	}
	var decoded domain.Library
	if err := libraryformat.UnmarshalLibrary(snapshot, &decoded); err != nil || decoded.Notes[0].Title != "Updated title" {
		t.Fatalf("exported snapshot unreadable: %+v err=%v", decoded.Notes[0], err)
	}
	if err := repo.WriteRaw([]byte(`{"notebooks":[],"notes":[{"id":"invalid"}]}`)); err == nil {
		t.Fatal("invalid snapshot accepted")
	}
	still, _ := repo.Load()
	if still.Notes[0].Title != "Updated title" {
		t.Fatal("invalid import modified database")
	}
	replacement := []byte(`{"notebooks":[{"id":"b","name":"Imported","parentId":null}],"notes":[{"id":"n","notebookId":"b","title":"Imported note","body":"body","tags":["x"],"status":"Active","updatedAt":123}]}`)
	if err := repo.WriteRaw(replacement); err != nil {
		t.Fatal(err)
	}
	imported, err := repo.Load()
	if err != nil || len(imported.Notes) != 1 || imported.Notes[0].Title != "Imported note" {
		t.Fatalf("import result=%+v err=%v", imported, err)
	}
}

func parityLibrary() domain.Library {
	work := "b1"
	home := "b2"
	child := "b3"
	created := float64(1700000000000)
	pinned := true
	unread := true
	deleted := float64(1710000000000)
	books := []domain.Notebook{{ID: work, Name: "Work"}, {ID: home, Name: "Home"}, {ID: child, Name: "API", ParentID: &work}}
	notes := []domain.Note{
		{ID: "n1", NotebookID: &work, Title: "Release plan", Body: "Deploy checklist and release notes", Tags: []string{"release", "plan"}, Status: "Active", UpdatedAt: 10, CreatedAt: &created, Pinned: &pinned},
		{ID: "n2", NotebookID: &home, Title: "Weekend ideas", Body: "Go hiking and read a book", Tags: []string{"ideas"}, Status: "On hold", UpdatedAt: 20, CreatedAt: &created},
		{ID: "n3", NotebookID: &child, Title: "API notes 猫", Body: "Endpoint retryCount with rocket 🚀 and café", Tags: []string{"api", "release"}, Status: "Active", UpdatedAt: 30, CreatedAt: &created, AgentUnread: &unread},
		{ID: "n4", NotebookID: &work, Title: "Quoted phrase", Body: "This has \"release notes\" in quotes", Tags: []string{}, Status: "Completed", UpdatedAt: 5, CreatedAt: &created},
		{ID: "n5", NotebookID: &home, Title: "Trashed", Body: "go release retryCount", Tags: []string{"release"}, Status: "Active", UpdatedAt: 40, DeletedAt: &deleted},
		{ID: "n6", NotebookID: nil, Title: "Unfiled thoughts", Body: "go somewhere", Tags: []string{"misc"}, Status: "Dropped", UpdatedAt: 1, CreatedAt: &created},
	}
	return domain.Library{Notebooks: books, Notes: notes}
}

func ids(notes []domain.Note) []string {
	out := make([]string, len(notes))
	for i, n := range notes {
		out[i] = n.ID
	}
	return out
}

func setupCanonical(t *testing.T, lib domain.Library) (*testRepo, string) {
	t.Helper()
	profile := t.TempDir()
	notesPath := filepath.Join(profile, "notes.json")
	repo, err := openTest(profile, notesPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Initialize(&lib); err != nil {
		t.Fatal(err)
	}
	return repo, profile
}

func TestSearchParityWithInMemory(t *testing.T) {
	lib := parityLibrary()
	repo, _ := setupCanonical(t, lib)
	defer repo.Close()
	queries := []string{
		"", "release", "tag:release", "-tag:release", "status:Active", `status:"On hold"`,
		"book:Work", "notebook:Home", "title:plan", "is:pinned", "is:unread", "-is:unread",
		`"release notes"`, "tag:release -status:Dropped", "go", "-go", "release notes",
		"猫", "🚀", "café", "retryCount", "-tag:api status:Active", "tag:release tag:api",
		"title:API -tag:release", "quoted", "no-such-thing", "is:other", "book:API",
	}
	orders := []string{"updated-desc", "updated-asc", "created-desc", "created-asc", "title-asc", "title-desc", "manual"}
	bookWork, bookHome := "b1", "b2"
	optionSets := []search.Options{
		{},
		{NotebookID: &bookWork},
		{NotebookID: &bookHome},
		{Tag: "release"},
		{Status: "Active"},
		{PinnedOnly: true},
		{NotebookID: &bookWork, Tag: "release", Status: "Active"},
	}
	for _, q := range queries {
		for _, opts := range optionSets {
			opts.Search = q
			for _, order := range orders {
				opts.Order = order
				want := ids(search.VisibleNotes(&lib, opts))
				gotNotes, err := repo.Search(opts)
				if err != nil {
					t.Fatalf("search %q opts=%+v order=%s: %v", q, opts, order, err)
				}
				got := ids(gotNotes)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("parity mismatch q=%q opts=%+v order=%s\n got=%v\nwant=%v", q, opts, order, got, want)
				}
			}
		}
	}
}

func TestDerivedRebuildFallbackAndCanonicalSave(t *testing.T) {
	lib := parityLibrary()
	repo, profile := setupCanonical(t, lib)
	before, err := repo.Search(search.Options{Search: "release"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.DB.Exec(`DROP TABLE notes_fts`); err != nil {
		t.Fatal(err)
	}
	repo.Close()
	reopened, err := openTest(profile, filepath.Join(profile, "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	after, err := reopened.Search(search.Options{Search: "release"})
	if err != nil || !reflect.DeepEqual(ids(before), ids(after)) {
		t.Fatalf("rebuild FTS mismatch: %v vs %v err=%v", ids(before), ids(after), err)
	}
	if _, err := reopened.DB.Exec(`DROP TABLE notes_fts`); err != nil {
		t.Fatal(err)
	}
	svc := librarytest.New(reopened.Repo)
	notified := ""
	svc.OnIndexError(func(message string) { notified = message })
	res, err := svc.SearchNotes(library.SearchNotesInput{Search: "release"})
	if err != nil || !reflect.DeepEqual(ids(before), ids(res)) {
		t.Fatalf("fallback search mismatch: %v vs %v err=%v", ids(before), ids(res), err)
	}
	if notified == "" || svc.IndexStatus() == "" {
		t.Fatal("derived fallback notice not surfaced")
	}
	if err := svc.UpdateNoteBody("n1", "updated while fallback"); err != nil {
		t.Fatalf("save failed during derived fallback: %v", err)
	}
	if _, err := reopened.DB.Exec(`SELECT COUNT(*) FROM notes_fts`); err != nil {
		t.Fatal("FTS was not rebuilt during save fallback")
	}
	if _, err := reopened.DB.Exec(`DROP TABLE counts`); err != nil {
		t.Fatal(err)
	}
	counts, err := reopened.Counts()
	if err != nil || counts.Tags["release"] != 2 {
		t.Fatalf("counts fallback = %+v err=%v", counts, err)
	}
	reopened.Close()
}

func TestCounts(t *testing.T) {
	repo, _ := setupCanonical(t, parityLibrary())
	defer repo.Close()
	counts, err := repo.Counts()
	if err != nil {
		t.Fatal(err)
	}
	if counts.Status["Active"] != 2 || counts.Tags["release"] != 2 || counts.Notebooks["b1"] != 2 {
		t.Fatalf("counts = %+v", counts)
	}
}

func generateLibrary(n int) domain.Library {
	books := []domain.Notebook{{ID: "b1", Name: "Bench"}, {ID: "b2", Name: "Other"}}
	notes := make([]domain.Note, n)
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("note-%06d", i)
		book := "b1"
		if i%3 == 0 {
			book = "b2"
		}
		status := "Active"
		if i%4 == 0 {
			status = "On hold"
		}
		body := fmt.Sprintf("Note %d go alpha", i)
		if i%10 == 0 {
			body += " needle"
		}
		created := float64(i)
		notes[i] = domain.Note{ID: id, NotebookID: &book, Title: fmt.Sprintf("Note %d", i), Body: body, Tags: []string{fmt.Sprintf("tag%d", i%20), "bench"}, Status: domain.NoteStatus(status), UpdatedAt: float64(i), CreatedAt: &created}
	}
	return domain.Library{Notebooks: books, Notes: notes}
}

func benchRepo(b *testing.B) *testRepo {
	b.Helper()
	dir := b.TempDir()
	repo, err := openTest(dir, filepath.Join(dir, "notes.json"))
	if err != nil {
		b.Fatal(err)
	}
	lib := generateLibrary(50000)
	if err := repo.Initialize(&lib); err != nil {
		b.Fatal(err)
	}
	return repo
}

func BenchmarkIndexSave(b *testing.B) {
	repo := benchRepo(b)
	defer repo.Close()
	lib, err := repo.Load()
	if err != nil {
		b.Fatal(err)
	}
	id := lib.Notes[0].ID
	svc := librarytest.New(repo.Repo)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := svc.UpdateNoteBody(id, fmt.Sprintf("updated %d", i)); err != nil {
			b.Fatal(err)
		}
		if _, err := svc.LoadNote(id); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCounts50k(b *testing.B) {
	repo := benchRepo(b)
	defer repo.Close()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := repo.Counts(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSearch2Chars50k(b *testing.B) {
	repo := benchRepo(b)
	defer repo.Close()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := repo.Search(search.Options{Search: "qq", Order: "updated-desc"}); err != nil {
			b.Fatal(err)
		}
	}
}

var _ = strings.Contains
var _ = time.Now

func TestMigrateAllValidFixturesPreserveSemantics(t *testing.T) {
	fixtures, _ := filepath.Glob(filepath.Join("..", "..", "..", "..", "..", "testdata", "library", "*.json"))
	for _, fixture := range fixtures {
		t.Run(filepath.Base(fixture), func(t *testing.T) {
			source, err := os.ReadFile(fixture)
			if err != nil {
				t.Fatal(err)
			}
			if err := libraryformat.ValidateJSON(source); err != nil {
				t.Skip("invalid fixture")
			}
			profile := t.TempDir()
			notesPath := filepath.Join(profile, "notes.json")
			if err := os.WriteFile(notesPath, source, 0o600); err != nil {
				t.Fatal(err)
			}
			repo, err := openTest(profile, notesPath)
			if err != nil {
				t.Fatal(err)
			}
			defer repo.Close()
			exported, err := repo.ReadRaw()
			if err != nil {
				t.Fatal(err)
			}
			var want, got any
			_ = json.Unmarshal(source, &want)
			_ = json.Unmarshal(exported, &got)
			if !reflect.DeepEqual(want, got) {
				t.Fatalf("fixture mismatch after migration:\n%s", exported)
			}
			if data, _ := os.ReadFile(notesPath); !reflect.DeepEqual(data, source) {
				t.Fatal("fixture source modified")
			}
		})
	}
}

func TestSaveRollbackOnTransactionFailure(t *testing.T) {
	repo, _ := setupCanonical(t, parityLibrary())
	defer repo.Close()
	if _, err := repo.DB.Exec(`CREATE TRIGGER fail_insert BEFORE INSERT ON notes WHEN NEW.id = 'trigger-fail' BEGIN SELECT RAISE(ABORT, 'forced failure'); END`); err != nil {
		t.Fatal(err)
	}
	lib, _ := repo.Load()
	lib.Notes = append(lib.Notes, domain.Note{ID: "trigger-fail", Title: "Fail", Body: "x", Tags: []string{}, Status: "Active", UpdatedAt: 99})
	if err := repo.Save(lib); err == nil {
		t.Fatal("expected transaction failure")
	}
	after, err := repo.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Notes) != len(lib.Notes)-1 {
		t.Fatalf("failed transaction left partial data: %d", len(after.Notes))
	}
	for _, note := range after.Notes {
		if note.ID == "trigger-fail" {
			t.Fatal("failed transaction persisted new note")
		}
	}
}

func TestInterruptedMigrationCanRetryWithoutDuplicates(t *testing.T) {
	profile := t.TempDir()
	notesPath := filepath.Join(profile, "notes.json")
	source := testLibraryRaw(t)
	if err := os.WriteFile(notesPath, source, 0o600); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(profile, "library.sqlite")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(libraryrepo.Schema); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT OR REPLACE INTO meta(key,value) VALUES('schema_version',?)`, libraryrepo.SchemaVersion); err != nil {
		t.Fatal(err)
	}
	db.Close()
	repo, err := openTest(profile, notesPath)
	if err != nil {
		t.Fatal(err)
	}
	first, _ := repo.Load()
	var migrated string
	_ = repo.DB.QueryRow(`SELECT value FROM meta WHERE key='migrated_from_json'`).Scan(&migrated)
	if migrated != "true" || len(first.Notes) == 0 {
		t.Fatal("retry migration did not complete")
	}
	repo.Close()
	repo2, err := openTest(profile, notesPath)
	if err != nil {
		t.Fatal(err)
	}
	defer repo2.Close()
	second, _ := repo2.Load()
	if len(second.Notes) != len(first.Notes) {
		t.Fatalf("retry duplicated notes: %d vs %d", len(second.Notes), len(first.Notes))
	}
}
