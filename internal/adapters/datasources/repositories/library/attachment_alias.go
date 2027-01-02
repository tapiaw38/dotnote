package library

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
)

var attachmentAliasID = regexp.MustCompile(`^[a-f0-9]{64}\.[a-z0-9]{1,10}$`)

func (r *repository) AttachmentAlias(ctx context.Context, sourceID string) (string, bool, error) {
	if err := ctx.Err(); err != nil {
		return "", false, err
	}
	if !attachmentAliasID.MatchString(sourceID) {
		return "", false, errors.New("invalid attachment alias")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return "", false, err
	}
	var stored string
	err := r.db.QueryRowContext(ctx, `SELECT stored_id FROM attachment_aliases WHERE source_id=?`, sourceID).Scan(&stored)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return stored, true, nil
}
