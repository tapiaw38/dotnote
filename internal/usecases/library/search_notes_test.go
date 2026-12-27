package library_test

import (
	"context"
	"encoding/json"
	"testing"

	"dotnote/internal/adapters/datasources/repositories"
	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	repositoryMocks "dotnote/internal/adapters/datasources/repositories/library/mocks"
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/library"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestSearchNotesReturnsPositiveTextTerms(t *testing.T) {
	tests := map[string]struct {
		query string
		want  []library.SearchTermOutputData
	}{
		"empty query": {"", []library.SearchTermOutputData{}},
		"qualifiers exclusions and phrases": {
			`title:"Project Plan" -draft -title:"Old Plan" tag:work status:Active book:Work notebook:Home is:unread "Road Map"`,
			[]library.SearchTermOutputData{{Field: "title", Value: "project plan"}, {Value: "road map"}},
		},
		"text and title terms retain order": {
			`title:plan -borrador tag:work ruta`,
			[]library.SearchTermOutputData{{Field: "title", Value: "plan"}, {Value: "ruta"}},
		},
		"unknown qualifier is text": {
			`other:"Some Words" -other:excluded`,
			[]library.SearchTermOutputData{{Value: "other:some words"}},
		},
		"unicode uses the search fold": {
			`ＦＯＯ title:K`,
			[]library.SearchTermOutputData{{Value: "foo"}, {Field: "title", Value: "k"}},
		},
		"only filters": {`tag:work -missing is:pinned title:""`, []library.SearchTermOutputData{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := repositoryMocks.NewMockRepository(ctrl)
			repo.EXPECT().ListNotes(gomock.Any(), libraryRepo.ListNotesFilterOptions{Search: tc.query}).Return([]domain.Note{{ID: "n", Title: "Note"}}, nil)
			repo.EXPECT().Notice().Return("")
			factory := appcontext.NewFactory(&repositories.Repositories{Library: repo}, &integrations.Integrations{}, appcontext.Config{})

			output, err := library.NewSearchNotesUsecase(factory).Execute(context.Background(), library.SearchNotesInput{Search: tc.query})

			require.Nil(t, err)
			require.Len(t, output.Data, 1)
			assert.Equal(t, "n", output.Data[0].ID)
			assert.Equal(t, tc.want, output.Terms)
			raw, marshalErr := json.Marshal(output.Terms)
			require.NoError(t, marshalErr)
			assert.NotEqual(t, "null", string(raw))
		})
	}
}
