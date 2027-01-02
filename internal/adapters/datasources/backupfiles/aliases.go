package backupfiles

import (
	"database/sql"
	"errors"
)

func (s *Store) AttachmentAliases(raw []byte) (map[string]string, error) {
	aliases := map[string]string{}
	_, err := withSnapshot(raw, func(db *sql.DB) error {
		var table int
		err := db.QueryRow(`SELECT 1 FROM sqlite_master WHERE type='table' AND name='attachment_aliases'`).Scan(&table)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		rows, err := db.Query(`SELECT source_id, stored_id FROM attachment_aliases`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var source, stored string
			if err := rows.Scan(&source, &stored); err != nil {
				return err
			}
			aliases[source] = stored
		}
		return rows.Err()
	})
	return aliases, err
}
