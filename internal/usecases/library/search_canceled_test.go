package library_test

import (
	"context"
	"testing"

	"dotnote/internal/adapters/datasources/repositories"
	libraryrepomocks "dotnote/internal/adapters/datasources/repositories/library/mocks"
	"dotnote/internal/adapters/integrations"
	indexstatusmocks "dotnote/internal/adapters/integrations/indexstatus/mocks"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/library"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestSearchNotesDoesNotReportAnExpiredContextAsABrokenIndex(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	repository := libraryrepomocks.NewMockRepository(ctrl)
	repository.EXPECT().ListNotes(gomock.Any(), gomock.Any()).Return(nil, context.Canceled)
	repository.EXPECT().GetLibrary(gomock.Any()).Return(nil, context.Canceled)
	monitor := indexstatusmocks.NewMockMonitor(ctrl)
	usecase := library.NewSearchNotesUsecase(appcontext.NewFactory(&repositories.Repositories{Library: repository}, &integrations.Integrations{IndexStatus: monitor}, appcontext.Config{}))

	_, err := usecase.Execute(ctx, library.SearchNotesInput{Search: "needle"})

	assert.NotNil(t, err)
}
