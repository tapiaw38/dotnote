//go:build linux && !cgo

package desktop

import (
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

func PrintHTMLToPDF(html, path, pageSize string) error {
	return apperrors.NewApplicationError(mappings.ExportPDFBuildError, nil)
}
