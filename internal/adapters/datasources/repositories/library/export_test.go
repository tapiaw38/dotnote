package library

import "database/sql"

const Schema = schema

func Database(r Repository) *sql.DB { return r.(*repository).db }

func ReplaceDatabase(r Repository, db *sql.DB) error {
	repository := r.(*repository)
	err := repository.db.Close()
	repository.db = db
	return err
}
