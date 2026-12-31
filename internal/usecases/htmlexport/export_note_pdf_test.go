package htmlexport

import (
	"context"
	"os"
	"strings"
	"testing"

	"dotnote/internal/adapters/datasources/documentfiles"
	"dotnote/internal/adapters/datasources/repositories"
	"dotnote/internal/adapters/integrations"
	pdfmocks "dotnote/internal/adapters/integrations/pdf/mocks"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/libraryfile"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestExportNotePDFSourceExcludesOriginMarkers(t *testing.T) {
	printer := pdfmocks.NewMockPrinter(gomock.NewController(t))
	printer.EXPECT().Print(gomock.Any(), "note.pdf", "").DoAndReturn(func(rendered, _, _ string) error {
		for _, marker := range []string{"origin-agent-marker", "origin-project-marker", "origin-branch-marker", "origin-commit-marker"} {
			if strings.Contains(rendered, marker) {
				t.Fatalf("PDF source exposed %q: %s", marker, rendered)
			}
		}
		return nil
	})
	usecase := NewExportNotePDFUsecase(appcontext.NewFactory(&repositories.Repositories{Documents: documentfiles.New()}, &integrations.Integrations{PDF: printer}, appcontext.Config{}))
	_, err := usecase.Execute(context.Background(), ExportNotePDFInput{Path: "note.pdf", Page: Page{ID: "page", HTML: "<p>Body</p>"}})
	require.Nil(t, err)
}

func TestExportNotePDFNeverPrintsOverTheOpenLibrary(t *testing.T) {
	profile := t.TempDir()
	require.NoError(t, os.WriteFile(libraryfile.Path(profile), []byte("library"), 0o600))
	printer := pdfmocks.NewMockPrinter(gomock.NewController(t))
	usecase := NewExportNotePDFUsecase(appcontext.NewFactory(nil, &integrations.Integrations{PDF: printer}, appcontext.Config{ProfileDir: profile}))

	_, err := usecase.Execute(context.Background(), ExportNotePDFInput{Path: libraryfile.Path(profile), Page: Page{ID: "page", HTML: "<p>Page</p>"}})

	require.NotNil(t, err)
	assert.Equal(t, mappings.ExportLiveLibraryError.Message, err.Message())
}
