package library

import (
	"context"
	"errors"
)

func (r *repository) SaveAttachmentAlias(ctx context.Context, sourceID, storedID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !attachmentAliasID.MatchString(sourceID) || !attachmentAliasID.MatchString(storedID) || sourceID == storedID {
		return errors.New("invalid attachment alias")
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `INSERT INTO attachment_aliases(source_id, stored_id) VALUES(?,?) ON CONFLICT(source_id) DO UPDATE SET stored_id=excluded.stored_id`, sourceID, storedID)
	return err
}
