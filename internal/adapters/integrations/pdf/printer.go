package pdf

import (
	"errors"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=printer.go -destination=mocks/printer_mock.go -package=mocks

type (
	Printer interface {
		Print(html, path, pageSize string) error
	}

	PrintFunc func(html, path, pageSize string) error

	printer struct {
		print         PrintFunc
		engineMissing error
	}
)

func NewPrinter(print PrintFunc, engineMissing error) Printer {
	return printer{print: print, engineMissing: engineMissing}
}

func (p printer) Print(html, path, pageSize string) error {
	err := p.print(html, path, pageSize)
	if p.engineMissing != nil && errors.Is(err, p.engineMissing) {
		return apperrors.NewApplicationError(mappings.ExportPDFEngineError, err)
	}
	return err
}
