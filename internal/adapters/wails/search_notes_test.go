package wailsadapter

import (
	"encoding/json"
	"testing"

	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/library/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestSearchNotesBindingReturnsTerms(t *testing.T) {
	ctrl := gomock.NewController(t)
	usecase := mocks.NewMockSearchNotesUsecase(ctrl)
	usecase.EXPECT().Execute(gomock.Any(), library.SearchNotesInput{Search: "title:plan route"}).Return(&library.SearchNotesOutput{
		Data:  []library.NoteOutputData{},
		Terms: []library.SearchTermOutputData{{Field: "title", Value: "plan"}, {Field: "", Value: "route"}},
	}, nil)
	api := NewLibraryAPI(library.Usecases{SearchNotes: usecase})

	output, err := api.SearchNotes(SearchNotesRequest{Search: "title:plan route"})

	require.NoError(t, err)
	raw, err := json.Marshal(output)
	require.NoError(t, err)
	assert.JSONEq(t, `{"data":[],"terms":[{"field":"title","value":"plan"},{"field":"","value":"route"}]}`, string(raw))
}
