package library_test

import (
	"context"
	"strings"
	"testing"

	"dotnote/internal/adapters/datasources/repositories"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/library/librarytest"

	"github.com/stretchr/testify/require"
)

func TestAppendNote(t *testing.T) {
	cases := map[string]struct {
		original string
		append   string
		want     string
		failure  bool
	}{
		"exact append":       {original: "abc", append: "\nXYZ", want: "abc\n\nXYZ"},
		"separator":          {original: "abc", append: "XYZ", want: "abc\nXYZ"},
		"already newline":    {original: "abc\n", append: "XYZ", want: "abc\nXYZ"},
		"separator at limit": {original: strings.Repeat("x", domain.MaxNoteBytes-1), append: "y", want: strings.Repeat("x", domain.MaxNoteBytes-1), failure: true},
		"empty append":       {original: "abc", append: "", want: "abc"},
		"too large":          {original: strings.Repeat("x", domain.MaxNoteBytes), append: "y", want: strings.Repeat("x", domain.MaxNoteBytes), failure: true},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			repo := &librarytest.Memory{Library: &domain.Library{Notes: []domain.Note{{ID: "note", Body: test.original}}}}
			usecase := library.NewAppendNoteUsecase(appcontext.NewFactory(&repositories.Repositories{Library: repo}, nil, appcontext.Config{}))
			_, err := usecase.Execute(context.Background(), library.AppendNoteInput{NoteID: "note", Body: test.append})
			if test.failure {
				require.NotNil(t, err)
			} else {
				require.Nil(t, err)
			}
			require.Equal(t, test.want, repo.Library.Notes[0].Body)
			if test.failure || test.append == "" {
				require.Zero(t, repo.Saves)
			}
		})
	}
}
