//go:build linux && !cgo

package desktop

import (
	"testing"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"

	"github.com/stretchr/testify/assert"
)

func TestPrintWithoutCgoReportsTheCatalogError(t *testing.T) {
	err := PrintHTMLToPDF("<p></p>", "note.pdf", "A4")
	assert.Equal(t, mappings.ExportPDFBuildError.Code, apperrors.Wrap(mappings.ExportPDFError, err).Code())
}
