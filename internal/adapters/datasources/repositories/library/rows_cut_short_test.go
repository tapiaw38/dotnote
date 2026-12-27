package library_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"path/filepath"
	"testing"

	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errCutShort = errors.New("read cut short")

type rowFault struct {
	query string
	after int
}

type faultyConnector struct {
	driver driver.Driver
	path   string
	fault  *rowFault
}

func (c faultyConnector) Driver() driver.Driver { return c.driver }

func (c faultyConnector) Connect(context.Context) (driver.Conn, error) {
	conn, err := c.driver.Open(c.path)
	if err != nil {
		return nil, err
	}
	return faultyConn{Conn: conn, fault: c.fault}, nil
}

type faultyConn struct {
	driver.Conn
	fault *rowFault
}

func (c faultyConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.Conn.(driver.QueryerContext).QueryContext(ctx, query, args)
	if err != nil || query != c.fault.query {
		return rows, err
	}
	return &cutRows{Rows: rows, remaining: c.fault.after}, nil
}

func (c faultyConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	return c.Conn.(driver.ExecerContext).ExecContext(ctx, query, args)
}

func (c faultyConn) BeginTx(ctx context.Context, options driver.TxOptions) (driver.Tx, error) {
	return c.Conn.(driver.ConnBeginTx).BeginTx(ctx, options)
}

type cutRows struct {
	driver.Rows
	remaining int
}

func (r *cutRows) Next(values []driver.Value) error {
	if r.remaining == 0 {
		return errCutShort
	}
	r.remaining--
	return r.Rows.Next(values)
}

func seededLibrary() *domain.Library {
	book := "book"
	note := func(id string) domain.Note {
		return domain.Note{ID: id, NotebookID: &book, Title: "Title " + id, Body: "needle " + id, Status: domain.NoteStatusActive, Tags: []string{"tag"}, UpdatedAt: 1}
	}
	return &domain.Library{
		Notebooks:   []domain.Notebook{{ID: book, Name: "Book"}},
		Notes:       []domain.Note{note("first"), note("second"), note("third")},
		Templates:   []domain.Template{{ID: "template", Title: "Template"}},
		Activity:    map[string]domain.DayActivity{"2026-01-01": {Created: 3}},
		ActivityDay: "2026-01-01",
		ActivityIDs: []string{"first"},
	}
}

func openFaultyLibrary(t *testing.T) (libraryrepo.Repository, *rowFault) {
	t.Helper()
	profile := t.TempDir()
	repository, err := libraryrepo.OpenRepository(context.Background(), profile, filepath.Join(profile, "notes.json"))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, repository.Close()) })
	require.NoError(t, repository.Initialize(context.Background(), seededLibrary()))
	fault := &rowFault{}
	faulty := sql.OpenDB(faultyConnector{driver: libraryrepo.Database(repository).Driver(), path: repository.DBPath(), fault: fault})
	faulty.SetMaxOpenConns(1)
	require.NoError(t, libraryrepo.ReplaceDatabase(repository, faulty))
	return repository, fault
}

const (
	notebooksQuery    = `SELECT notebook_json FROM notebooks ORDER BY seq, rowid`
	notesQuery        = `SELECT note_json FROM notes ORDER BY seq, rowid`
	templatesQuery    = `SELECT template_json FROM templates ORDER BY seq, rowid`
	activityQuery     = `SELECT day, created, edited FROM activity`
	dedupeQuery       = `SELECT day, note_id FROM activity_dedupe ORDER BY day DESC, position, note_id`
	bookExtrasQuery   = `SELECT id, extra_json FROM notebooks`
	tmplExtrasQuery   = `SELECT id, extra_json FROM templates`
	noteExtraQuery    = `SELECT extra_json FROM notes WHERE id = ?`
	noteRowQuery      = `SELECT rowid FROM notes WHERE id = ?`
	noteCountedQuery  = `SELECT status_raw, notebook_id, deleted_at FROM notes WHERE id = ?`
	noteTagsQuery     = `SELECT tag FROM tags WHERE note_id = ?`
	bookNamesQuery    = `SELECT id, name FROM notebooks`
	countedNotesQuery = `SELECT id, status_raw, notebook_id, deleted_at FROM notes`
	indexedNotesQuery = `SELECT rowid, id, title_fold, body_fold FROM notes`
)

func TestGetLibraryReportsAReadCutShort(t *testing.T) {
	tests := map[string]rowFault{
		"when reading notebooks": {query: notebooksQuery},
		"when reading notes":     {query: notesQuery, after: 1},
		"when reading templates": {query: templatesQuery},
		"when reading activity":  {query: activityQuery},
		"when reading today":     {query: dedupeQuery},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			repository, fault := openFaultyLibrary(t)
			*fault = tc

			library, err := repository.GetLibrary(context.Background())

			assert.ErrorIs(t, err, errCutShort)
			assert.Nil(t, library)
		})
	}
}

func TestUpdateLibraryDeletesNothingAfterAReadCutShort(t *testing.T) {
	repository, fault := openFaultyLibrary(t)
	*fault = rowFault{query: notesQuery, after: 1}

	err := repository.UpdateLibrary(context.Background(), func(library *domain.Library) (bool, error) {
		library.Notes[0].Title = "Renamed"
		return true, nil
	})

	assert.ErrorIs(t, err, errCutShort)
	*fault = rowFault{}
	current, err := repository.GetLibrary(context.Background())
	require.NoError(t, err)
	assert.Len(t, current.Notes, 3)
}

func TestSaveAbortsWhenItCannotReadWhatItReplaces(t *testing.T) {
	edit := func(library *domain.Library) { library.Notes[0].Title = "Renamed" }
	remove := func(library *domain.Library) { library.Notes = library.Notes[1:] }
	tests := map[string]struct {
		query  string
		change func(*domain.Library)
	}{
		"notebook extras":           {query: bookExtrasQuery, change: edit},
		"template extras":           {query: tmplExtrasQuery, change: edit},
		"the extras of an edit":     {query: noteExtraQuery, change: edit},
		"the index row of an edit":  {query: noteRowQuery, change: edit},
		"the counts of an edit":     {query: noteCountedQuery, change: edit},
		"the tags of an edit":       {query: noteTagsQuery, change: edit},
		"the index row of a delete": {query: noteRowQuery, change: remove},
		"the counts of a delete":    {query: noteCountedQuery, change: remove},
		"the tags of a delete":      {query: noteTagsQuery, change: remove},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			repository, fault := openFaultyLibrary(t)
			before, err := repository.GetLibrary(context.Background())
			require.NoError(t, err)
			changed, err := repository.GetLibrary(context.Background())
			require.NoError(t, err)
			tc.change(changed)
			*fault = rowFault{query: tc.query}

			err = repository.SaveLibrary(context.Background(), changed)

			assert.ErrorIs(t, err, errCutShort)
			*fault = rowFault{}
			current, err := repository.GetLibrary(context.Background())
			require.NoError(t, err)
			assert.Equal(t, before, current)
		})
	}
}

func TestOtherReadsReportBeingCutShort(t *testing.T) {
	ctx := context.Background()
	exported := func(r libraryrepo.Repository) error { _, err := r.ReadRaw(ctx); return err }
	imported := func(r libraryrepo.Repository) error {
		raw, err := r.ReadRaw(ctx)
		if err != nil {
			return err
		}
		return r.WriteRaw(ctx, raw)
	}
	scanned := func(r libraryrepo.Repository) error {
		if _, err := libraryrepo.Database(r).Exec(`DROP TABLE notes_fts`); err != nil {
			return err
		}
		_, err := r.ListNotes(ctx, libraryrepo.ListNotesFilterOptions{Search: "needle"})
		return err
	}
	tests := map[string]struct {
		query string
		call  func(libraryrepo.Repository) error
	}{
		"exporting notebooks":        {query: notebooksQuery, call: exported},
		"exporting notes":            {query: notesQuery, call: exported},
		"exporting templates":        {query: templatesQuery, call: exported},
		"exporting activity":         {query: activityQuery, call: exported},
		"exporting today":            {query: dedupeQuery, call: exported},
		"scanning notebooks":         {query: notebooksQuery, call: scanned},
		"scanning notes":             {query: notesQuery, call: scanned},
		"rebuilding the index":       {query: indexedNotesQuery, call: imported},
		"rebuilding the counts":      {query: countedNotesQuery, call: imported},
		"rebuilding the tag counts":  {query: noteTagsQuery, call: imported},
		"reloading the notebook map": {query: bookNamesQuery, call: imported},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			repository, fault := openFaultyLibrary(t)
			*fault = rowFault{query: tc.query}

			assert.ErrorIs(t, tc.call(repository), errCutShort)
		})
	}
}

func TestCountsAreRecomputedWhenTheStoredOnesAreCutShort(t *testing.T) {
	repository, fault := openFaultyLibrary(t)
	*fault = rowFault{query: `SELECT kind, key, value FROM counts`, after: 1}

	counts, err := repository.Counts(context.Background())

	require.NoError(t, err)
	assert.Equal(t, map[string]int{"Active": 3}, counts.Status)
	assert.Equal(t, map[string]int{"tag": 3}, counts.Tags)
	assert.Equal(t, map[string]int{"book": 3}, counts.Notebooks)
}

func TestCountsFollowUnfiledNotes(t *testing.T) {
	ctx := context.Background()
	repository, _ := openFaultyLibrary(t)
	deletedAt := 5.0
	require.NoError(t, repository.UpdateLibrary(ctx, func(library *domain.Library) (bool, error) {
		library.Notes[0].NotebookID, library.Notes[1].NotebookID = nil, nil
		library.Notes[0].DeletedAt = &deletedAt
		return true, nil
	}))
	require.NoError(t, repository.UpdateLibrary(ctx, func(library *domain.Library) (bool, error) {
		library.Notes[0].Title = "Edited in the trash"
		return true, nil
	}))

	counts, err := repository.Counts(ctx)
	require.NoError(t, err)
	assert.Equal(t, map[string]int{"Active": 2}, counts.Status)

	require.NoError(t, repository.UpdateLibrary(ctx, func(library *domain.Library) (bool, error) {
		library.Notes = []domain.Note{library.Notes[0], library.Notes[2]}
		return true, nil
	}))
	counts, err = repository.Counts(ctx)
	require.NoError(t, err)
	assert.Equal(t, map[string]int{"Active": 1}, counts.Status)
}
