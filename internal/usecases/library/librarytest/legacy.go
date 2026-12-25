package librarytest

import (
	"context"
	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	"time"

	"dotnote/internal/domain"
	"dotnote/internal/platform/search"
)

type Legacy struct{ Repo libraryRepo.Repository }

func (l Legacy) Load() (*domain.Library, error) { return l.Repo.GetLibrary(context.Background()) }
func (l Legacy) Save(lib *domain.Library) error {
	return l.Repo.SaveLibrary(context.Background(), lib)
}
func (l Legacy) Update(lib *domain.Library) error { return l.Save(lib) }
func (l Legacy) CanonicalRepository() bool        { return true }
func (l Legacy) Initialize(lib *domain.Library) error {
	return l.Repo.Initialize(context.Background(), lib)
}
func (l Legacy) LoadNote(id string) (*domain.Note, error) {
	note, err := l.Repo.GetNote(context.Background(), libraryRepo.GetNoteFilterOptions{ID: id})
	if err == nil && note == nil {
		err = libraryRepo.ErrNoteNotFound
	}
	return note, err
}
func (l Legacy) MutateNoteText(id string, now time.Time, change func(*domain.Note) error) error {
	return l.Repo.UpdateNoteText(context.Background(), id, now, change)
}
func (l Legacy) Search(options search.Options) ([]domain.Note, error) {
	return l.Repo.ListNotes(context.Background(), libraryRepo.ListNotesFilterOptions(options))
}
func (l Legacy) Counts() (libraryRepo.Counts, error) { return l.Repo.Counts(context.Background()) }
func (l Legacy) HasLibrary() error                   { return l.Repo.HasLibrary(context.Background()) }
func (l Legacy) SnapshotBytes() ([]byte, error) {
	return l.Repo.SnapshotBytes(context.Background())
}
func (l Legacy) SnapshotLibrary(data []byte) (*domain.Library, error) {
	return l.Repo.SnapshotLibrary(context.Background(), data)
}
func (l Legacy) RestoreSnapshotBytes(data []byte) error {
	return l.Repo.RestoreSnapshotBytes(context.Background(), data)
}
func (l Legacy) ReadRaw() ([]byte, error) { return l.Repo.ReadRaw(context.Background()) }
func (l Legacy) WriteRaw(data []byte) error {
	return l.Repo.WriteRaw(context.Background(), data)
}
func (l Legacy) Notice() string { return l.Repo.Notice() }
func (l Legacy) Close() error   { return l.Repo.Close() }
func (l Legacy) DBPath() string { return l.Repo.DBPath() }

func OpenLegacy(profileDir, notesPath string) (Legacy, error) {
	repo, err := libraryRepo.OpenRepository(context.Background(), profileDir, notesPath)
	return Legacy{Repo: repo}, err
}
