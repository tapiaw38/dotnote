package library

import (
	"context"
	"database/sql"

	"dotnote/internal/domain"
)

type AttachmentCleanupChanges struct {
	SetOrphans    map[string]int64
	DeleteOrphans []string
	DeleteAliases []string
}

func (r *repository) CleanAttachments(ctx context.Context, decide func(*domain.Library, map[string]string, map[string]int64) (AttachmentCleanupChanges, error)) error {
	return r.write(ctx, func(tx *sql.Tx) (*domain.Library, error) {
		lib, err := readLibrary(ctx, tx)
		if err != nil {
			return nil, err
		}
		aliases, err := cleanupAliases(ctx, tx)
		if err != nil {
			return nil, err
		}
		orphans, err := cleanupOrphans(ctx, tx)
		if err != nil {
			return nil, err
		}
		changes, err := decide(lib, aliases, orphans)
		if err != nil {
			return nil, err
		}
		if len(changes.SetOrphans)+len(changes.DeleteOrphans)+len(changes.DeleteAliases) == 0 {
			return nil, nil
		}
		for id, since := range changes.SetOrphans {
			if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO attachment_orphans(id,unreferenced_since) VALUES(?,?)`, id, since); err != nil {
				return nil, err
			}
		}
		for _, id := range changes.DeleteOrphans {
			if _, err := tx.ExecContext(ctx, `DELETE FROM attachment_orphans WHERE id=?`, id); err != nil {
				return nil, err
			}
		}
		for _, id := range changes.DeleteAliases {
			if _, err := tx.ExecContext(ctx, `DELETE FROM attachment_aliases WHERE source_id=?`, id); err != nil {
				return nil, err
			}
		}
		return lib, nil
	})
}

func cleanupAliases(ctx context.Context, tx *sql.Tx) (map[string]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT source_id,stored_id FROM attachment_aliases`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var source, stored string
		if err := rows.Scan(&source, &stored); err != nil {
			return nil, err
		}
		out[source] = stored
	}
	return out, rows.Err()
}

func cleanupOrphans(ctx context.Context, tx *sql.Tx) (map[string]int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id,unreferenced_since FROM attachment_orphans`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var id string
		var since int64
		if err := rows.Scan(&id, &since); err != nil {
			return nil, err
		}
		out[id] = since
	}
	return out, rows.Err()
}
