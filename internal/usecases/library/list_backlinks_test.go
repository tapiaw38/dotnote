package library_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"dotnote/internal/adapters/datasources/repositories"
	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/adapters/markdown"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/library"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	backlinkTarget = "aaaaaaaa-1111-4222-8333-444455556666"
	backlinkOther  = "bbbbbbbb-1111-4222-8333-444455556666"
)

func TestListBacklinks(t *testing.T) {
	link := "[Target](dotnote:" + backlinkTarget + ")"
	authority := "[Target](dotnote://" + backlinkTarget + "/#part)"
	upper := "[Target](DOTNOTE:AAAAAAAA-1111-4222-8333-444455556666#part)"
	at := func(id, notebook, body string, updated float64) domain.Note {
		return domain.Note{ID: id, NotebookID: &notebook, Title: id, Body: body, Tags: []string{}, Status: domain.NoteStatusActive, UpdatedAt: updated}
	}
	trashed := at("trashed", "work", link, 9)
	trashed.DeletedAt = new(float64)
	lib := domain.Library{
		Notebooks: []domain.Notebook{{ID: "work", Name: "Work"}, {ID: "private", Name: "Private"}},
		Notes: []domain.Note{
			at(backlinkTarget, "work", link, 1),
			at("twice", "work", "intro\n"+link+"\n\n"+upper, 5),
			at("upper", "private", upper, 7),
			at("authority", "private", authority, 6),
			at("code", "work", "`"+link+"`\n\n```\n"+link+"\n```\n<!-- "+link+" -->", 3),
			at("mention", "work", "dotnote:"+backlinkTarget, 2),
			at(backlinkOther, "work", "nothing", 4),
			trashed,
		},
	}
	cases := map[string]struct {
		notebooks []string
		index     bool
		want      []string
	}{
		"index":                    {index: true, want: []string{"upper", "authority", "twice"}},
		"without index":            {want: []string{"upper", "authority", "twice"}},
		"notebooks with index":     {index: true, notebooks: []string{"work"}, want: []string{"twice"}},
		"notebooks without index":  {notebooks: []string{"work"}, want: []string{"twice"}},
		"no shared notebook":       {index: true, notebooks: []string{}, want: []string{}},
		"unrelated notebook scope": {notebooks: []string{"missing"}, want: []string{}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			repo, err := libraryRepo.OpenRepository(context.Background(), dir, filepath.Join(dir, "notes.json"))
			require.NoError(t, err)
			defer repo.Close()
			require.NoError(t, repo.Initialize(context.Background(), lib.Clone()))
			if !tc.index {
				db, openErr := sql.Open("sqlite", repo.DBPath())
				require.NoError(t, openErr)
				defer db.Close()
				_, err = db.Exec(`DROP TABLE notes_fts`)
				require.NoError(t, err)
			}
			factory := appcontext.NewFactory(&repositories.Repositories{Library: repo}, &integrations.Integrations{Renderer: markdown.New()}, appcontext.Config{})

			output, appErr := library.NewListBacklinksUsecase(factory).Execute(context.Background(), library.ListBacklinksInput{NoteID: backlinkTarget, NotebookIDs: tc.notebooks})

			require.Nil(t, appErr)
			assert.Equal(t, tc.index, repo.Notice() == "")
			got := []string{}
			for _, item := range output.Data {
				got = append(got, item.NoteID)
				if item.NoteID == "twice" {
					assert.Equal(t, []library.BacklinkLineOutputData{{Line: 2, Text: link}, {Line: 4, Text: upper}}, item.Lines)
				}
			}
			assert.Equal(t, tc.want, got)
		})
	}
}
