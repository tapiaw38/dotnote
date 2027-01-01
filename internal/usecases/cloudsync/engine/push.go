package engine

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/synccrypto"
)

func (e *Engine) push(ctx context.Context, state domain.SyncState, userID string, key synccrypto.LibraryKey) (bool, int, error) {
	pending, err := e.store.ListSyncPending(ctx)
	if err != nil {
		return false, 0, err
	}
	if len(pending) == 0 {
		return false, 0, nil
	}
	jobs, skipped, err := e.planUploads(ctx, state.LibraryID, pending)
	if err != nil {
		return false, skipped, err
	}
	jobs = orderUploads(jobs)
	for start := 0; start < len(jobs); {
		end := batchEnd(jobs, start)
		conflict, err := e.uploadBatch(ctx, state, userID, key, jobs[start:end])
		if err != nil {
			return false, skipped, err
		}
		if conflict {
			return true, skipped, nil
		}
		start = end
	}
	return false, skipped, nil
}

func (e *Engine) planUploads(ctx context.Context, libraryID string, pending []domain.SyncPending) ([]uploadJob, int, error) {
	jobs := []uploadJob{}
	skipped := 0
	for _, item := range pending {
		equal, err := pendingEqualsBase(item)
		if err != nil {
			return nil, skipped, err
		}
		if equal {
			if err := e.store.ConfirmSync(ctx, libraryID, item.Kind, item.ID, item.Stamp, item.Revision, item.BaseJSON); err != nil {
				return nil, skipped, err
			}
			continue
		}
		job, err := encodeJob(item)
		if err == errSkipLocal {
			if err := e.store.ConfirmSync(ctx, libraryID, item.Kind, item.ID, item.Stamp, item.Revision, item.BaseJSON); err != nil {
				return nil, skipped, err
			}
			continue
		}
		if err != nil {
			skipped++
			continue
		}
		jobs = append(jobs, job)
	}
	return jobs, skipped, nil
}
