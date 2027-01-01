package engine

import (
	"context"

	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"dotnote/internal/platform/synccrypto"
)

func (e *Engine) retireBlobs(ctx context.Context, state domain.SyncState, key synccrypto.LibraryKey, refs map[string]bool, index map[string]library.SyncBlob) error {
	live := map[string]bool{}
	for id := range refs {
		live[key.BlobEntityID(id)] = true
	}
	now := e.clock.Now().UnixMilli()
	for entity, row := range index {
		if live[entity] && row.UnreferencedSince != 0 {
			if err := e.store.SetSyncBlobUnreferenced(ctx, state.LibraryID, entity, 0); err != nil {
				return err
			}
		}
		if !blobLive(row) || live[entity] {
			continue
		}
		if row.UnreferencedSince == 0 {
			if err := e.store.SetSyncBlobUnreferenced(ctx, state.LibraryID, entity, now); err != nil {
				return err
			}
			continue
		}
		if now-row.UnreferencedSince < blobKeep.Milliseconds() {
			continue
		}
		if err := e.deleteBlob(ctx, state, entity, row); err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) deleteBlob(ctx context.Context, state domain.SyncState, entity string, row library.SyncBlob) error {
	results, err := e.client.Commit(ctx, state.LibraryID, []Change{{EntityID: entity, BaseRevision: row.Revision, Deleted: true}})
	if err != nil {
		return classify(err)
	}
	if len(results) != 1 {
		return temporary()
	}
	result := results[0]
	if result.Status == "accepted" || (result.Status == "conflict" && result.Deleted) {
		revision := result.Revision
		if revision == 0 {
			revision = row.Revision + 1
		}
		return e.store.SaveSyncBlob(ctx, state.LibraryID, library.SyncBlob{EntityID: entity, Revision: revision, Deleted: true})
	}
	if result.Status != "conflict" {
		return temporary()
	}
	return e.store.SaveSyncBlob(ctx, state.LibraryID, library.SyncBlob{EntityID: entity, Revision: result.Revision, ObjectID: result.ObjectID, Deleted: result.Deleted})
}
