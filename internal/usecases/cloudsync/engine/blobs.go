package engine

import (
	"context"
	"errors"
	"sort"
	"time"

	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"dotnote/internal/platform/synccrypto"
)

const blobDay = 24 * time.Hour
const blobKeep = 30 * 24 * time.Hour

type blobJob struct {
	id  string
	row library.SyncBlob
}

func (e *Engine) syncAttachments(ctx context.Context, state domain.SyncState, userID string, key synccrypto.LibraryKey) (bool, error) {
	if e.files == nil || !e.shouldScanBlobs() {
		return false, nil
	}
	lib, err := e.store.GetLibrary(ctx)
	if err != nil {
		return false, err
	}
	refs := referencedBlobs(lib, e.files)
	rows, err := e.store.ListSyncBlobs(ctx)
	if err != nil {
		return false, err
	}
	index := blobIndex(rows)
	downloads, uploads, err := e.planBlobs(ctx, key, refs, index)
	if err != nil {
		return false, err
	}
	left := len(downloads) + len(uploads)
	e.setBlobPending(left)
	downloaded := false
	var failed error
	for i, job := range append(downloads, uploads...) {
		settled := true
		if i < len(downloads) {
			settled, err = e.downloadBlob(ctx, state, userID, key, job.id, job.row)
			downloaded = downloaded || settled && err == nil
		} else {
			settled, err = e.uploadBlob(ctx, state, userID, key, job.id, job.row)
		}
		if err != nil {
			if stopsBlobs(ctx, err) {
				return downloaded, err
			}
			failed = err
			continue
		}
		if !settled {
			e.rejectBlob(job)
		}
		left--
		e.setBlobPending(left)
	}
	if failed != nil {
		return downloaded, failed
	}
	if err := e.retireBlobs(ctx, state, key, refs, index); err != nil {
		return downloaded, err
	}
	if err := e.reportUnused(ctx, state, key); err != nil {
		e.touchBlobs()
	} else {
		e.mu.Lock()
		e.blobDirty = false
		e.blobAt = e.clock.Now().UnixMilli()
		e.mu.Unlock()
	}
	return downloaded, nil
}

func (e *Engine) planBlobs(ctx context.Context, key synccrypto.LibraryKey, refs map[string]bool, index map[string]library.SyncBlob) (downloads, uploads []blobJob, err error) {
	rejected := 0
	for id := range refs {
		job := blobJob{id: id, row: index[key.BlobEntityID(id)]}
		local, localErr := e.blobLocal(ctx, id)
		if localErr != nil {
			return nil, nil, localErr
		}
		live := blobLive(job.row)
		if local == live {
			continue
		}
		if e.blobRejected(job) {
			rejected++
			continue
		}
		if live {
			downloads = append(downloads, job)
		} else {
			uploads = append(uploads, job)
		}
	}
	sort.Slice(downloads, func(i, j int) bool { return downloads[i].id < downloads[j].id })
	sort.Slice(uploads, func(i, j int) bool { return uploads[i].id < uploads[j].id })
	e.mu.Lock()
	e.blobSkipped = rejected
	e.mu.Unlock()
	return downloads, uploads, nil
}

func stopsBlobs(ctx context.Context, err error) bool {
	if ctx.Err() != nil || errors.Is(err, library.ErrSyncInactive) {
		return true
	}
	var stopped halt
	return errors.As(classify(err), &stopped) && !stopped.temporary
}

func (e *Engine) shouldScanBlobs() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.blobDirty || e.clock.Now().UnixMilli()-e.blobAt >= blobDay.Milliseconds()
}

func (e *Engine) touchBlobs() {
	e.mu.Lock()
	e.blobDirty = true
	e.mu.Unlock()
}

func (e *Engine) setBlobPending(pending int) {
	e.mu.Lock()
	e.blobPending = pending
	e.mu.Unlock()
}

func (e *Engine) rejectBlob(job blobJob) {
	e.mu.Lock()
	e.blobBad[job.id] = job.row.Revision
	e.blobSkipped++
	e.mu.Unlock()
}

func (e *Engine) blobRejected(job blobJob) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	revision, ok := e.blobBad[job.id]
	return ok && revision == job.row.Revision
}

func blobIndex(rows []library.SyncBlob) map[string]library.SyncBlob {
	index := map[string]library.SyncBlob{}
	for _, row := range rows {
		index[row.EntityID] = row
	}
	return index
}

func blobLive(row library.SyncBlob) bool {
	return row.Revision > 0 && !row.Deleted && row.ObjectID != ""
}
