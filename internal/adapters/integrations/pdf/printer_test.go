package pdf

import (
	"errors"
	"testing"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"

	"github.com/stretchr/testify/assert"
)

func TestPrintExplainsAMissingEngine(t *testing.T) {
	failure := errors.New("boom")
	missing := errors.New("engine missing")
	tests := map[string]struct {
		result error
		code   string
	}{
		"when printing works":        {},
		"when the engine is missing": {result: missing, code: mappings.ExportPDFEngineError.Code},
		"when printing fails":        {result: failure, code: mappings.ExportPDFError.Code},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			err := NewPrinter(func(string, string, string) error { return tc.result }, missing).Print("<p></p>", "note.pdf", "A4")
			if tc.result == nil {
				assert.NoError(t, err)
				return
			}
			assert.Equal(t, tc.code, apperrors.Wrap(mappings.ExportPDFError, err).Code())
		})
	}
}
