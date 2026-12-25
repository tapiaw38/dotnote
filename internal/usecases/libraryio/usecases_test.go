package libraryio

import (
	"context"
	"errors"
	"testing"

	"dotnote/internal/adapters/datasources/markdownio"
	"dotnote/internal/adapters/datasources/markdownio/mocks"
	"dotnote/internal/adapters/datasources/repositories"
	libraryMocks "dotnote/internal/adapters/datasources/repositories/library/mocks"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type transferMocks struct {
	library  *libraryMocks.MockRepository
	scanner  *mocks.MockScanRepository
	exporter *mocks.MockExportRepository
}

func TestUsecases_Errors(t *testing.T) {
	ctx := context.Background()
	failure := errors.New("/home/u/notes: denied")
	tests := map[string]struct {
		prepare func(transferMocks)
		execute func(Usecases) apperrors.ApplicationError
		code    string
	}{
		"import file": {
			prepare: func(m transferMocks) { m.scanner.EXPECT().ScanFile("f").Return(markdownio.ImportScan{}, failure) },
			execute: func(u Usecases) apperrors.ApplicationError {
				_, err := u.ImportMarkdownFile.Execute(ctx, ImportMarkdownFileInput{Path: "f"})
				return err
			},
			code: "import:read:internal",
		},
		"import folder": {
			prepare: func(m transferMocks) {
				m.scanner.EXPECT().ScanFolder("f").Return(markdownio.ImportScan{Files: []markdownio.ImportFile{{}}}, nil)
				m.library.EXPECT().UpdateLibrary(gomock.Any(), gomock.Any()).Return(failure)
			},
			execute: func(u Usecases) apperrors.ApplicationError {
				_, err := u.ImportMarkdownFolder.Execute(ctx, ImportMarkdownFolderInput{Path: "f"})
				return err
			},
			code: "import:save:internal",
		},
		"export tree": {
			prepare: func(m transferMocks) {
				m.library.EXPECT().GetLibrary(gomock.Any()).Return(&domain.Library{}, nil)
				m.exporter.EXPECT().ExportTree("p", gomock.Any(), nil).Return(markdownio.ExportResult{}, failure)
			},
			execute: func(u Usecases) apperrors.ApplicationError {
				_, err := u.ExportMarkdownTree.Execute(ctx, ExportMarkdownTreeInput{Parent: "p"})
				return err
			},
			code: "export:write:internal",
		},
		"export a missing note": {
			prepare: func(m transferMocks) { m.library.EXPECT().GetLibrary(gomock.Any()).Return(&domain.Library{}, nil) },
			execute: func(u Usecases) apperrors.ApplicationError {
				_, err := u.ExportMarkdownFile.Execute(ctx, ExportMarkdownFileInput{NoteID: "n"})
				return err
			},
			code: "note:get:not-found",
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := transferMocks{libraryMocks.NewMockRepository(ctrl), mocks.NewMockScanRepository(ctrl), mocks.NewMockExportRepository(ctrl)}
			tc.prepare(m)
			factory := appcontext.NewFactory(&repositories.Repositories{Library: m.library, Scanner: m.scanner, Exporter: m.exporter}, nil, appcontext.Config{})

			err := tc.execute(NewUsecases(factory))

			if assert.NotNil(t, err) {
				assert.Equal(t, tc.code, err.Code())
				assert.NotContains(t, err.Message(), "/home/")
			}
		})
	}
}
