package library

import "database/sql"

const Schema = schema

func Database(r Repository) *sql.DB { return r.(*repository).db }
