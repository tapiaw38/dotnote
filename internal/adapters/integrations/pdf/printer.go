package pdf

import (
	"errors"

	"dotnote/internal/adapters/desktop"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=printer.go -destination=mocks/printer_mock.go -package=mocks

type (
	Printer interface {
		Print(html, path, pageSize string) error
	}

	printer struct {
		print func(html, path, pageSize string) error
	}
)

func NewPrinter() Printer { return printer{print: desktop.PrintHTMLToPDF} }

func (p printer) Print(html, path, pageSize string) error {
	err := p.print(html, path, pageSize)
	if errors.Is(err, desktop.ErrPDFBrowserMissing) {
		return apperrors.NewApplicationError(mappings.ExportPDFEngineError, err)
	}
	return err
}
