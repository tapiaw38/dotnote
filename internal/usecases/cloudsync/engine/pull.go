package engine

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/synccrypto"
)

type opened struct {
	change  RemoteChange
	kind    string
	id      string
	content string
	note    *domain.Note
	book    *domain.Notebook
	tmpl    *domain.Template
	ignore  bool
}

func (e *Engine) pull(ctx context.Context, state domain.SyncState, userID string, key synccrypto.LibraryKey) (bool, error) {
	changes, cursor, err := e.downloadChanges(ctx, state)
	if err != nil {
		return false, err
	}
	text, blobs := splitChanges(key, changes)
	if err := e.saveBlobChanges(ctx, state.LibraryID, blobs); err != nil {
		return false, err
	}
	fresh, err := e.unapplied(ctx, key, text)
	if err != nil {
		return false, err
	}
	if len(fresh) == 0 {
		if cursor == state.Cursor {
			return false, nil
		}
		if err := e.store.AdvanceSyncCursor(ctx, state.LibraryID, cursor); err != nil {
			return false, err
		}
		return false, nil
	}
	items, err := e.openChanges(ctx, state, userID, key, fresh)
	if err != nil {
		return false, err
	}
	return e.applyOpened(ctx, state, cursor, items)
}

func (e *Engine) unapplied(ctx context.Context, key synccrypto.LibraryKey, changes []RemoteChange) ([]RemoteChange, error) {
	if len(changes) == 0 {
		return nil, nil
	}
	bases, err := e.store.ListSyncBases(ctx)
	if err != nil {
		return nil, err
	}
	known := map[string]int64{}
	for _, base := range bases {
		known[key.EntityID(base.Kind, base.ID)] = base.Revision
	}
	fresh := []RemoteChange{}
	for _, change := range changes {
		revision, ok := known[change.EntityID]
		if ok && change.Revision < revision {
			return nil, pause("library_changed")
		}
		if ok && change.Revision == revision {
			continue
		}
		fresh = append(fresh, change)
	}
	return fresh, nil
}

func (e *Engine) downloadChanges(ctx context.Context, state domain.SyncState) ([]RemoteChange, int64, error) {
	after := state.Cursor
	cursor := state.Cursor
	var changes []RemoteChange
	for {
		page, err := e.client.Changes(ctx, state.LibraryID, after)
		if err != nil {
			return nil, 0, classify(err)
		}
		for _, change := range page.Changes {
			if change.Seq <= state.Cursor || change.Revision < 1 {
				return nil, 0, pause("library_changed")
			}
			changes = append(changes, change)
			cursor = change.Seq
		}
		if !page.HasMore {
			return changes, cursor, nil
		}
		if page.Next <= after {
			return nil, 0, temporary()
		}
		after = page.Next
	}
}
