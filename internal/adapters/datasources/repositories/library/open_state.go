package library

import (
	"context"
	"dotnote/internal/platform/libraryfile"
	"dotnote/internal/platform/search"
	"errors"
)

type noteState struct {
	updatedAt  float64
	createdAt  float64
	titleHash  uint64
	bodyHash   uint64
	bodyLen    int
	tagHash    uint64
	tagCount   int
	status     string
	notebook   string
	notebookID string
	pinned     bool
	unread     bool
	deleted    float64
	order      float64
	sourceTmpl string
	published  string
	revCount   int
	revSig     string
}

func fold(value string) string { return search.Fold(value) }

func Blocked(err error) Repository {
	return BlockedAt("", "", err)
}

func BlockedAt(profileDir, notesPath string, err error) Repository {
	if err == nil {
		err = errors.New("canonical library database is unavailable")
	}
	path := ""
	if profileDir != "" {
		path = libraryfile.Path(profileDir)
	}
	return &repository{err: err, profileDir: profileDir, notesPath: notesPath, path: path, states: map[string]noteState{}, seqs: map[string]float64{}}
}

func (r *repository) check() error {
	if r == nil {
		return errors.New("canonical library database is unavailable")
	}
	if r.err != nil {
		return r.err
	}
	if r.db == nil {
		return errors.New("canonical library database is unavailable")
	}
	return nil
}

func (r *repository) DBPath() string { return r.path }

func (r *repository) Notice() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.derivedNote
}

func (r *repository) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.db != nil {
		err := r.db.Close()
		r.db = nil
		return err
	}
	return nil
}

func (r *repository) HasLibrary(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return err
	}
	var one int
	return r.db.QueryRowContext(ctx, `SELECT 1 FROM meta LIMIT 1`).Scan(&one)
}
