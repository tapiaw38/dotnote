package library_test

import (
	"database/sql"

	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/usecases/library/librarytest"
)

type testRepo struct {
	librarytest.Legacy
	DB *sql.DB
}

func openTest(profileDir, notesPath string) (*testRepo, error) {
	legacy, err := librarytest.OpenLegacy(profileDir, notesPath)
	if err != nil {
		return nil, err
	}
	return &testRepo{Legacy: legacy, DB: libraryrepo.Database(legacy.Repo)}, nil
}
