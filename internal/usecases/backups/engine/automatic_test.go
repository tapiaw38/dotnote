package engine_test

import (
	"context"
	"dotnote/internal/usecases/library/librarytest"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dotnote/internal/adapters/datasources/backupfiles"
	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"dotnote/internal/usecases/backups/engine"
)

func automaticFixture(t *testing.T) (*engine.Automatic, librarytest.Legacy, string, string) {
	t.Helper()
	profile := t.TempDir()
	repo, err := librarytest.OpenLegacy(profile, filepath.Join(profile, "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	book := "b"
	if err := repo.Initialize(&domain.Library{Notebooks: []domain.Notebook{{ID: book, Name: "Book"}}, Notes: []domain.Note{}}); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "destination")
	if err := os.Mkdir(dest, 0o700); err != nil {
		t.Fatal(err)
	}
	fileStore := backupfiles.New()
	svc := engine.New(repo.Repo, fileStore, nil)
	return engine.NewAutomatic(profile, svc, fileStore, 60*time.Second), repo, profile, dest
}

func TestAutomaticApplyCoalescesAndDisableKeepsSnapshot(t *testing.T) {
	a, repo, _, dest := automaticFixture(t)
	if a.Get().Enabled {
		t.Fatal("unexpected enabled")
	}
	state, err := a.Apply(dest)
	if err != nil {
		t.Fatal(err)
	}
	if !state.Enabled || state.File == nil || !strings.HasSuffix(*state.File, "library.sqlite") {
		t.Fatalf("status=%+v", state)
	}
	for i, body := range []string{"one", "two"} {
		lib, _ := repo.Load()
		if len(lib.Notes) == 0 {
			book := "b"
			now := float64(i + 1)
			lib.Notes = append(lib.Notes, domain.Note{ID: "1", NotebookID: &book, Title: "a", Body: body, Tags: []string{}, Status: "Active", UpdatedAt: now})
		} else {
			lib.Notes[0].Body = body
			lib.Notes[0].UpdatedAt = float64(i + 1)
		}
		if err := repo.Save(lib); err != nil {
			t.Fatal(err)
		}
		a.Changed()
	}
	a.Flush()
	got := a.Get()
	lib, err := engine.New(repo.Repo, backupfiles.New(), nil).Read(context.Background(), *got.File)
	if err != nil || len(lib.Notes) == 0 || lib.Notes[0].Body != "two" {
		t.Fatalf("latest backup not flushed: %v %v", lib, err)
	}
	if _, err = a.Disable(); err != nil {
		t.Fatal(err)
	}
	if got = a.Get(); got.Enabled {
		t.Fatal("not disabled")
	}
	if _, err = os.Stat(*state.File); err != nil {
		t.Fatal("disable removed snapshot")
	}
}

func TestAutomaticRejectsForeignOwnerAndPausesOnBrokenLibrary(t *testing.T) {
	a, _, profile, dest := automaticFixture(t)
	if _, err := a.Apply(dest); err != nil {
		t.Fatal(err)
	}
	otherProfile := t.TempDir()
	otherRepo, err := librarytest.OpenLegacy(otherProfile, filepath.Join(otherProfile, "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer otherRepo.Close()
	if err := otherRepo.Initialize(&domain.Library{Notebooks: []domain.Notebook{{ID: "b", Name: "B"}}, Notes: []domain.Note{}}); err != nil {
		t.Fatal(err)
	}
	files := backupfiles.New()
	other := engine.NewAutomatic(otherProfile, engine.New(otherRepo.Repo, files, nil), files, time.Second)
	if _, err = other.Apply(dest); err == nil || !strings.Contains(err.Error(), "belongs to another library") {
		t.Fatalf("foreign owner error=%v", err)
	}
	blocked := libraryrepo.BlockedAt(profile, filepath.Join(profile, "notes.json"), errors.New("canonical database corrupt"))
	restarted := engine.NewAutomatic(profile, engine.New(blocked, files, nil), files, time.Second)
	if !restarted.Get().Paused {
		t.Fatal("broken library did not pause backup")
	}
	if status := restarted.Now(); status.Problem == "" {
		t.Fatal("broken library not reported")
	}
}

func TestAutomaticReportsDisconnectedDestinationWithoutReplacing(t *testing.T) {
	a, repo, _, dest := automaticFixture(t)
	status, err := a.Apply(dest)
	if err != nil {
		t.Fatal(err)
	}
	if status.File == nil {
		t.Fatal("backup file missing")
	}
	lib, _ := repo.Load()
	lib.Notes = append(lib.Notes, domain.Note{ID: "n", Title: "n", Body: "b", Tags: []string{}, Status: "Active", UpdatedAt: 1})
	if err := repo.Save(lib); err != nil {
		t.Fatal(err)
	}
	a.Changed()
	a.Flush()
	if err := os.Rename(dest, dest+"-off"); err != nil {
		t.Fatal(err)
	}
	state := a.Now()
	if state.Problem == "" {
		t.Fatal("missing destination not reported")
	}
	movedFile := filepath.Join(dest+"-off", "Dotnote Backup", "data", "library.sqlite")
	if _, err = os.Stat(movedFile); err != nil {
		t.Fatal("last snapshot removed")
	}
}
