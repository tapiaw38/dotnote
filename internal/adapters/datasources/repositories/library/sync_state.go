package library

import (
	"context"
	"strconv"

	"dotnote/internal/domain"
)

func (r *repository) SyncState(ctx context.Context) (domain.SyncState, error) {
	if err := ctx.Err(); err != nil {
		return domain.SyncState{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return domain.SyncState{}, err
	}
	enabled, _ := r.readMeta(ctx, "sync_enabled")
	userID, _ := r.readMeta(ctx, "sync_user_id")
	libraryID, _ := r.readMeta(ctx, "sync_library_id")
	cursorText, _ := r.readMeta(ctx, "sync_cursor")
	cursor, _ := strconv.ParseInt(cursorText, 10, 64)
	return domain.SyncState{Enabled: enabled == "true", UserID: userID, LibraryID: libraryID, Cursor: cursor}, nil
}
