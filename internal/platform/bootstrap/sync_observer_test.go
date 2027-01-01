package bootstrap

import (
	"context"
	"testing"
	"time"

	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
)

type observedRepository struct{ library.Repository }

func (observedRepository) UpdateLibrary(ctx context.Context, fn func(*domain.Library) (bool, error)) error {
	_, err := fn(&domain.Library{})
	return err
}
func (observedRepository) UpdateNoteText(ctx context.Context, id string, now time.Time, fn func(*domain.Note) error) error {
	return fn(&domain.Note{})
}
func (observedRepository) ApplyRemote(context.Context, string, []domain.SyncBase, domain.SyncApply) error {
	return nil
}

func TestObserverNotifiesLocalWritesButNotRemote(t *testing.T) {
	observer := &syncObserver{Repository: observedRepository{}}
	count := 0
	observer.setListener(func() { count++ })
	if err := observer.UpdateLibrary(context.Background(), func(*domain.Library) (bool, error) { return true, nil }); err != nil {
		t.Fatal(err)
	}
	if err := observer.UpdateNoteText(context.Background(), "note", time.Now(), func(*domain.Note) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := observer.ApplyRemote(context.Background(), "library", nil, nil); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("notifications: %d", count)
	}
}
