package wailsadapter

import (
	"testing"

	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/library/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestListBacklinksBindingPassesTheNote(t *testing.T) {
	ctrl := gomock.NewController(t)
	usecase := mocks.NewMockListBacklinksUsecase(ctrl)
	want := &library.ListBacklinksOutput{Data: []library.BacklinkOutputData{{NoteID: "other"}}}
	usecase.EXPECT().Execute(gomock.Any(), library.ListBacklinksInput{NoteID: "note"}).Return(want, nil)
	api := NewLibraryAPI(library.Usecases{ListBacklinks: usecase})

	output, err := api.ListBacklinks(ListBacklinksRequest{NoteID: "note"})

	require.NoError(t, err)
	assert.Equal(t, want, output)
}
