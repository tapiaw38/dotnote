package library_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSyncWritesMarkEachPath(t *testing.T) {
	repository := openRepository(t)
	ctx := context.Background()
	lib, err := repository.GetLibrary(ctx)
	require.NoError(t, err)
	noteID := lib.Notes[0].ID

	require.NoError(t, repository.UpdateNoteText(ctx, noteID, time.Now(), func(note *domain.Note) error {
		note.Body = "text path"
		note.UpdatedAt = 11
		return nil
	}))
	textMark := pendingByID(t, repository, domain.SyncKindNote, noteID)
	require.NotNil(t, textMark.Note)
	assert.Equal(t, "text path", textMark.Note.Body)

	require.NoError(t, repository.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		lib.Notes[0].Title = "library path"
		lib.Notes[0].UpdatedAt = 12
		return true, nil
	}))
	libraryMark := pendingByID(t, repository, domain.SyncKindNote, noteID)
	assert.Greater(t, libraryMark.Stamp, textMark.Stamp)

	require.NoError(t, libraryrepo.Apply(ctx, repository, func(lib *domain.Library) (bool, error) {
		lib.Notes[0].Title = "apply path"
		return true, nil
	}))
	applyMark := pendingByID(t, repository, domain.SyncKindNote, noteID)
	assert.Greater(t, applyMark.Stamp, libraryMark.Stamp)

	require.NoError(t, repository.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		kept := lib.Notes[:0]
		for _, note := range lib.Notes {
			if note.ID != noteID {
				kept = append(kept, note)
			}
		}
		lib.Notes = kept
		return true, nil
	}))
	deleted := pendingByID(t, repository, domain.SyncKindNote, noteID)
	assert.Nil(t, deleted.Note)
	assert.Greater(t, deleted.Stamp, applyMark.Stamp)
}

func TestConfirmKeepsPendingWhenStampChanged(t *testing.T) {
	repository := openRepository(t)
	ctx := context.Background()
	lib, err := repository.GetLibrary(ctx)
	require.NoError(t, err)
	noteID := lib.Notes[0].ID
	require.NoError(t, repository.UpdateNoteText(ctx, noteID, time.Now(), func(note *domain.Note) error {
		note.Body = "first"
		note.UpdatedAt = 21
		return nil
	}))
	listed := pendingByID(t, repository, domain.SyncKindNote, noteID)
	require.NoError(t, repository.UpdateNoteText(ctx, noteID, time.Now(), func(note *domain.Note) error {
		note.Body = "second"
		note.UpdatedAt = 22
		return nil
	}))
	require.NoError(t, repository.EnableSync(ctx, "user", "library"))
	require.NoError(t, repository.ConfirmSync(ctx, "library", domain.SyncKindNote, noteID, listed.Stamp, 1, `{"format":1}`))
	again := pendingByID(t, repository, domain.SyncKindNote, noteID)
	assert.NotEqual(t, listed.Stamp, again.Stamp)
	assert.Equal(t, "second", again.Note.Body)
	assert.Equal(t, int64(1), again.Revision)
	assert.Equal(t, `{"format":1}`, again.BaseJSON)
}

func TestApplyRemoteFailureLeavesLibraryUntouched(t *testing.T) {
	repository := openRepository(t)
	ctx := context.Background()
	before, err := repository.GetLibrary(ctx)
	require.NoError(t, err)
	require.NoError(t, repository.EnableSync(ctx, "user", "library"))
	err = repository.ApplyRemote(ctx, "library", nil, func(lib *domain.Library, _ []domain.SyncBase) (*domain.Library, []domain.SyncBase, int64, []domain.SyncKey, error) {
		lib.Notes[0].Status = "nope"
		lib.Notes[0].Title = "broken"
		return lib, []domain.SyncBase{{Kind: domain.SyncKindNote, ID: lib.Notes[0].ID, Revision: 4, BaseJSON: "base"}}, 9, nil, nil
	})
	require.Error(t, err)
	after, err := repository.GetLibrary(ctx)
	require.NoError(t, err)
	assert.Equal(t, before.Notes[0].Title, after.Notes[0].Title)
	state, err := repository.SyncState(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(0), state.Cursor)
	pending := pendingByID(t, repository, domain.SyncKindNote, before.Notes[0].ID)
	assert.Zero(t, pending.Revision)
	assert.Empty(t, pending.BaseJSON)
}

func TestApplyRemoteSettlesMatchingEntities(t *testing.T) {
	repository := openRepository(t)
	ctx := context.Background()
	lib, err := repository.GetLibrary(ctx)
	require.NoError(t, err)
	noteID := lib.Notes[0].ID
	require.NoError(t, repository.EnableSync(ctx, "user", "library"))
	err = repository.ApplyRemote(ctx, "library", []domain.SyncBase{{Kind: domain.SyncKindNote, ID: noteID}}, func(lib *domain.Library, bases []domain.SyncBase) (*domain.Library, []domain.SyncBase, int64, []domain.SyncKey, error) {
		require.Len(t, bases, 1)
		lib.Notes[0].Body = "remote body"
		lib.Notes[0].UpdatedAt = 30
		return lib, []domain.SyncBase{{Kind: domain.SyncKindNote, ID: noteID, Revision: 2, BaseJSON: "remote"}}, 5, []domain.SyncKey{{Kind: domain.SyncKindNote, ID: noteID}}, nil
	})
	require.NoError(t, err)
	state, err := repository.SyncState(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(5), state.Cursor)
	pending, err := repository.ListSyncPending(ctx)
	require.NoError(t, err)
	for _, item := range pending {
		assert.False(t, item.Kind == domain.SyncKindNote && item.ID == noteID)
	}
	after, err := repository.GetLibrary(ctx)
	require.NoError(t, err)
	assert.Equal(t, "remote body", after.Notes[0].Body)
}

func TestRestoreSnapshotDisablesSync(t *testing.T) {
	repository := openRepository(t)
	ctx := context.Background()
	require.NoError(t, repository.EnableSync(ctx, "user", "library"))
	snapshot, err := repository.SnapshotBytes(ctx)
	require.NoError(t, err)
	require.NoError(t, repository.RestoreSnapshotBytes(ctx, snapshot))
	state, err := repository.SyncState(ctx)
	require.NoError(t, err)
	assert.False(t, state.Enabled)
	assert.Empty(t, state.UserID)
	pending, err := repository.ListSyncPending(ctx)
	require.NoError(t, err)
	assert.Empty(t, pending)
}

func TestSyncStampIsNotReusedAfterClear(t *testing.T) {
	repository := openRepository(t)
	ctx := context.Background()
	lib, err := repository.GetLibrary(ctx)
	require.NoError(t, err)
	noteID := lib.Notes[0].ID
	require.NoError(t, repository.UpdateNoteText(ctx, noteID, time.Now(), func(note *domain.Note) error {
		note.Body = "one"
		note.UpdatedAt = 41
		return nil
	}))
	first := pendingByID(t, repository, domain.SyncKindNote, noteID)
	require.NoError(t, repository.EnableSync(ctx, "user", "library"))
	first = pendingByID(t, repository, domain.SyncKindNote, noteID)
	require.NoError(t, repository.ConfirmSync(ctx, "library", domain.SyncKindNote, noteID, first.Stamp, 1, "base"))
	require.NoError(t, repository.UpdateNoteText(ctx, noteID, time.Now(), func(note *domain.Note) error {
		note.Body = "two"
		note.UpdatedAt = 42
		return nil
	}))
	second := pendingByID(t, repository, domain.SyncKindNote, noteID)
	assert.Greater(t, second.Stamp, first.Stamp)
}

func TestSyncConcurrentReadsAndWrites(t *testing.T) {
	repository := openRepository(t)
	ctx := context.Background()
	lib, err := repository.GetLibrary(ctx)
	require.NoError(t, err)
	noteID := lib.Notes[0].ID
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_ = repository.UpdateNoteText(ctx, noteID, time.Now(), func(note *domain.Note) error {
				note.Body = fmt.Sprintf("concurrent %d", i)
				note.UpdatedAt = float64(50 + i)
				return nil
			})
			_, _ = repository.ListSyncPending(ctx)
			_, _ = repository.SyncState(ctx)
		}(i)
	}
	wg.Wait()
	pending := pendingByID(t, repository, domain.SyncKindNote, noteID)
	require.NotNil(t, pending.Note)
}

func TestLargeLibraryApplyRewritesOnlyChangedNote(t *testing.T) {
	repository := openRepository(t)
	ctx := context.Background()
	lib := &domain.Library{Notebooks: []domain.Notebook{}, Notes: make([]domain.Note, 5000)}
	for i := range lib.Notes {
		lib.Notes[i] = domain.Note{ID: fmt.Sprintf("note-%04d", i), Title: "Title", Body: "Body", Status: domain.NoteStatusActive, Tags: []string{}, UpdatedAt: 1}
	}
	require.NoError(t, repository.SaveLibrary(ctx, lib))
	require.NoError(t, repository.EnableSync(ctx, "user", "library"))
	pending, err := repository.ListSyncPending(ctx)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(pending), 5000)
	before := map[string]string{}
	db := libraryrepo.Database(repository)
	rows, err := db.Query(`SELECT id, note_json FROM notes`)
	require.NoError(t, err)
	for rows.Next() {
		var id, raw string
		require.NoError(t, rows.Scan(&id, &raw))
		before[id] = raw
	}
	require.NoError(t, rows.Close())
	changed := "note-0007"
	err = repository.ApplyRemote(ctx, "library", []domain.SyncBase{{Kind: domain.SyncKindNote, ID: changed}}, func(current *domain.Library, _ []domain.SyncBase) (*domain.Library, []domain.SyncBase, int64, []domain.SyncKey, error) {
		note := current.NoteByID(changed)
		note.Body = "changed"
		note.UpdatedAt = 2
		return current, []domain.SyncBase{{Kind: domain.SyncKindNote, ID: changed, Revision: 1, BaseJSON: "changed"}}, 1, []domain.SyncKey{{Kind: domain.SyncKindNote, ID: changed}}, nil
	})
	require.NoError(t, err)
	rows, err = db.Query(`SELECT id, note_json FROM notes`)
	require.NoError(t, err)
	defer rows.Close()
	rewritten := 0
	for rows.Next() {
		var id, raw string
		require.NoError(t, rows.Scan(&id, &raw))
		if raw != before[id] {
			rewritten++
			assert.Equal(t, changed, id)
		}
	}
	require.NoError(t, rows.Err())
	assert.Equal(t, 1, rewritten)
}
