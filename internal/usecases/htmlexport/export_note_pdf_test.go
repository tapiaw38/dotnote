package htmlexport

import (
	"context"
	"os"
	"testing"

	"dotnote/internal/adapters/integrations"
	pdfmocks "dotnote/internal/adapters/integrations/pdf/mocks"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/libraryfile"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestExportNotePDFNeverPrintsOverTheOpenLibrary(t *testing.T) {
	profile := t.TempDir()
	require.NoError(t, os.WriteFile(libraryfile.Path(profile), []byte("library"), 0o600))
	printer := pdfmocks.NewMockPrinter(gomock.NewController(t))
	usecase := NewExportNotePDFUsecase(appcontext.NewFactory(nil, &integrations.Integrations{PDF: printer}, appcontext.Config{ProfileDir: profile}))

	_, err := usecase.Execute(context.Background(), ExportNotePDFInput{Path: libraryfile.Path(profile), Page: Page{ID: "page", HTML: "<p>Page</p>"}})

	require.NotNil(t, err)
	assert.Equal(t, mappings.ExportLiveLibraryError.Message, err.Message())
}
