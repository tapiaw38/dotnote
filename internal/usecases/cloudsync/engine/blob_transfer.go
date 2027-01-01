package engine

import (
	"context"

	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"dotnote/internal/platform/synccodec"
	"dotnote/internal/platform/synccrypto"
)

func (e *Engine) downloadBlob(ctx context.Context, state domain.SyncState, userID string, key synccrypto.LibraryKey, id string, row library.SyncBlob) (bool, error) {
	objects, err := e.client.Download(ctx, state.LibraryID, []string{row.ObjectID})
	if err != nil {
		return false, classify(err)
	}
	if len(objects) != 1 {
		return false, temporary()
	}
	plain, err := synccrypto.Open(key, synccrypto.ObjectAAD{UserID: userID, LibraryID: state.LibraryID, EntityID: row.EntityID, ObjectID: row.ObjectID, Revision: uint64(row.Revision)}, objects[0].Data)
	if err != nil {
		return false, nil
	}
	got, data, err := synccodec.DecodeBlob(plain)
	if err != nil || got != id || key.BlobEntityID(got) != row.EntityID {
		return false, nil
	}
	if err := e.files.Put(id, data); err != nil {
		return false, err
	}
	return true, nil
}

func (e *Engine) uploadBlob(ctx context.Context, state domain.SyncState, userID string, key synccrypto.LibraryKey, id string, row library.SyncBlob) (bool, error) {
	data, err := e.files.Read(id)
	if err != nil {
		return false, nil
	}
	plain, err := synccodec.EncodeBlob(id, data)
	if err != nil {
		return false, nil
	}
	objectID, err := synccrypto.GenerateObjectID()
	if err != nil {
		return false, temporary()
	}
	entity := key.BlobEntityID(id)
	sealed, err := synccrypto.Seal(key, synccrypto.ObjectAAD{UserID: userID, LibraryID: state.LibraryID, EntityID: entity, ObjectID: objectID, Revision: uint64(row.Revision + 1)}, plain)
	if err != nil {
		return false, pause("key")
	}
	if err := e.client.Upload(ctx, state.LibraryID, []Object{{ID: objectID, Data: sealed}}); err != nil {
		return false, classify(err)
	}
	results, err := e.client.Commit(ctx, state.LibraryID, []Change{{EntityID: entity, BaseRevision: row.Revision, ObjectID: objectID}})
	if err != nil {
		return false, classify(err)
	}
	if len(results) != 1 {
		return false, temporary()
	}
	result := results[0]
	accepted := result.Status == "accepted" || (result.Status == "conflict" && result.ObjectID == objectID)
	if accepted {
		revision := result.Revision
		if revision == 0 {
			revision = row.Revision + 1
		}
		return true, e.store.SaveSyncBlob(ctx, state.LibraryID, library.SyncBlob{EntityID: entity, Revision: revision, ObjectID: objectID})
	}
	if result.Status != "conflict" {
		return false, temporary()
	}
	return true, e.store.SaveSyncBlob(ctx, state.LibraryID, library.SyncBlob{EntityID: entity, Revision: result.Revision, ObjectID: result.ObjectID, Deleted: result.Deleted})
}
