package library_test

import (
	"context"
	"testing"

	"dotnote/internal/adapters/datasources/repositories"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/library/librarytest"

	"github.com/stretchr/testify/require"
)

func TestResolveNote(t *testing.T) {
	first := "abcd0000-1111-2222-3333-444444444444"
	second := "abcd9999-1111-2222-3333-444444444444"
	third := "beef0000-1111-2222-3333-444444444444"
	repo := &librarytest.Memory{Library: &domain.Library{Notes: []domain.Note{
		{ID: first, Title: "Same"},
		{ID: second, Title: "Same"},
		{ID: third, Title: "Unique"},
		{ID: "eeee0000-1111-2222-3333-444444444444", Title: first},
		{ID: "dddd0000-1111-2222-3333-444444444444", Title: ""},
		{ID: "cccc0000-1111-2222-3333-444444444444", Title: "   "},
	}}}
	usecase := library.NewResolveNoteUsecase(appcontext.NewFactory(&repositories.Repositories{Library: repo}, nil, appcontext.Config{}))
	cases := map[string]struct {
		ref, id    string
		candidates int
	}{
		"full beats matching title": {first, first, 1},
		"empty":                     {"", "", 0},
		"spaces":                    {"   ", "", 0},
		"prefix":                    {"beef", third, 1},
		"short prefix":              {"bee", "", 0},
		"ambiguous prefix":          {"abcd", "", 2},
		"duplicate title":           {"Same", "", 2},
		"title":                     {"Unique", third, 1},
		"missing":                   {"nothing", "", 0},
		"link":                      {"dotnote:" + first + "#L1", first, 1},
		"authority link":            {"dotnote://" + third, third, 1},
		"invalid link":              {"dotnote:beef", "", 0},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			output, err := usecase.Execute(context.Background(), library.ResolveNoteInput{Reference: test.ref})
			require.Nil(t, err)
			require.Equal(t, test.id, output.Data.ID)
			require.Len(t, output.Data.Candidates, test.candidates)
		})
	}
}
