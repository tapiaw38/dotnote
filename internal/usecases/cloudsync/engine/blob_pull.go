package engine

import (
	"context"

	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/platform/synccrypto"
)

func splitChanges(key synccrypto.LibraryKey, changes []RemoteChange) ([]RemoteChange, []RemoteChange) {
	text := []RemoteChange{}
	blobs := []RemoteChange{}
	for _, change := range changes {
		if key.IsBlobEntity(change.EntityID) {
			blobs = append(blobs, change)
			continue
		}
		text = append(text, change)
	}
	return text, blobs
}

func (e *Engine) saveBlobChanges(ctx context.Context, libraryID string, changes []RemoteChange) error {
	if len(changes) == 0 {
		return nil
	}
	stored, err := e.store.ListSyncBlobs(ctx)
	if err != nil {
		return err
	}
	known := map[string]int64{}
	for _, item := range stored {
		known[item.EntityID] = item.Revision
	}
	e.touchBlobs()
	for _, change := range changes {
		if revision, ok := known[change.EntityID]; ok && change.Revision <= revision {
			continue
		}
		item := library.SyncBlob{EntityID: change.EntityID, Revision: change.Revision, ObjectID: change.ObjectID, Deleted: change.Deleted}
		if err := e.store.SaveSyncBlob(ctx, libraryID, item); err != nil {
			return err
		}
		known[change.EntityID] = change.Revision
	}
	return nil
}
