package library

import (
	"context"
	"database/sql"
	"dotnote/internal/domain"
)

func saveActivityTx(ctx context.Context, tx *sql.Tx, lib *domain.Library) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM activity`); err != nil {
		return err
	}
	for day, activity := range lib.Activity {
		if _, err := tx.ExecContext(ctx, `INSERT INTO activity(day,created,edited) VALUES(?,?,?)`, day, activity.Created, activity.Edited); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM activity_dedupe`); err != nil {
		return err
	}
	if lib.ActivityDay != "" {
		for i, id := range lib.ActivityIDs {
			if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO activity_dedupe(day,note_id,position) VALUES(?,?,?)`, lib.ActivityDay, id, i); err != nil {
				return err
			}
		}
	}
	return nil
}
