package wailsadapter

import (
	"testing"

	"dotnote/internal/usecases/aiassistant"
	"dotnote/internal/usecases/aiassistant/mocks"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestAILinkedContextBindings(t *testing.T) {
	ctrl := gomock.NewController(t)
	suggest := mocks.NewMockSuggestUsecase(ctrl)
	linked := mocks.NewMockSetLinkedContextUsecase(ctrl)
	suggest.EXPECT().Execute(gomock.Any(), aiassistant.SuggestInput{ID: "1", Before: "b", NoteID: "n", Links: []string{"l"}}).Return(&aiassistant.SuggestOutput{}, nil)
	linked.EXPECT().Execute(gomock.Any(), aiassistant.SetLinkedContextInput{Enabled: true}).Return(&aiassistant.SetLinkedContextOutput{}, nil)
	api := NewAIAPI(aiassistant.Usecases{Suggest: suggest, SetLinkedContext: linked})

	_, suggestErr := api.Suggest(SuggestRequest{ID: "1", Before: "b", NoteID: "n", Links: []string{"l"}})
	_, linkedErr := api.SetLinkedContext(SetLinkedContextRequest{Enabled: true})

	require.NoError(t, suggestErr)
	require.NoError(t, linkedErr)
}
