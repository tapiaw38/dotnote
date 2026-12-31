package library

import (
	"context"
	"database/sql"
)

func (r *repository) seqForSaveLocked(ctx context.Context, save *noteSave, index int, cached bool) (float64, bool, error) {
	id := save.lib.Notes[index].ID
	if cached {
		if seq, ok := r.seqs[id]; ok {
			return seq, true, nil
		}
		return r.nextSeqLocked(save, index), true, nil
	}
	var stored sql.NullFloat64
	found, err := readIfPresent(save.tx.QueryRowContext(ctx, `SELECT seq FROM notes WHERE id = ?`, id), &stored)
	if err != nil {
		return 0, false, err
	}
	if found && stored.Valid {
		return stored.Float64, true, nil
	}
	return r.nextSeqLocked(save, index), found, nil
}
