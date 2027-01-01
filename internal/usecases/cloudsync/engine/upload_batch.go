package engine

import (
	"context"

	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"dotnote/internal/platform/synccrypto"
)

func (e *Engine) uploadBatch(ctx context.Context, state domain.SyncState, userID string, key synccrypto.LibraryKey, jobs []uploadJob) (bool, error) {
	objects := []Object{}
	changes := []Change{}
	prepared := make([]uploadJob, len(jobs))
	for i, job := range jobs {
		if job.deleted {
			if err := e.store.SaveSyncInflight(ctx, state.LibraryID, library.SyncInflight{Kind: job.kind, ID: job.id, Revision: job.revision}); err != nil {
				return false, err
			}
			changes = append(changes, Change{EntityID: key.EntityID(job.kind, job.id), BaseRevision: job.revision, Deleted: true})
			prepared[i] = job
			continue
		}
		objectID, err := synccrypto.GenerateObjectID()
		if err != nil {
			return false, temporary()
		}
		packed, err := synccrypto.Compress(job.content)
		if err != nil {
			return false, err
		}
		sealed, err := synccrypto.Seal(key, synccrypto.ObjectAAD{UserID: userID, LibraryID: state.LibraryID, EntityID: key.EntityID(job.kind, job.id), ObjectID: objectID, Revision: uint64(job.revision + 1)}, packed)
		if err != nil {
			return false, pause("key")
		}
		if err := e.store.SaveSyncInflight(ctx, state.LibraryID, library.SyncInflight{Kind: job.kind, ID: job.id, ObjectID: objectID, Revision: job.revision, ContentJSON: string(job.content)}); err != nil {
			return false, err
		}
		objects = append(objects, Object{ID: objectID, Data: sealed})
		changes = append(changes, Change{EntityID: key.EntityID(job.kind, job.id), BaseRevision: job.revision, ObjectID: objectID})
		job.objectID = objectID
		prepared[i] = job
	}
	if len(objects) > 0 {
		if err := e.client.Upload(ctx, state.LibraryID, objects); err != nil {
			return false, classify(err)
		}
	}
	results, err := e.client.Commit(ctx, state.LibraryID, changes)
	if err != nil {
		return false, classify(err)
	}
	return e.finishBatch(ctx, state.LibraryID, prepared, changes, results)
}
