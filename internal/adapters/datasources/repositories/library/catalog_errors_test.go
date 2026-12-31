package library_test

import (
	"context"
	"testing"
	"time"

	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"

	"github.com/stretchr/testify/assert"
)

func TestRejectedSavesReportCatalogErrors(t *testing.T) {
	tests := map[string]struct {
		change func(*domain.Note)
		want   mappings.ErrorDetails
	}{
		"when the status is unknown":   {change: func(n *domain.Note) { n.Status = "Unknown" }, want: mappings.NoteStatusInvalidError},
		"when a tag is marked invalid": {change: func(n *domain.Note) { n.Tags = []string{"__invalid__x"} }, want: mappings.LibraryNoteTagsInvalidError},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			app, _ := openSharedProfile(t)
			err := app.UpdateNoteText(context.Background(), "kept", time.UnixMilli(10), func(n *domain.Note) error {
				tc.change(n)
				return nil
			})
			if assert.Error(t, err) {
				assert.Equal(t, tc.want.Code, apperrors.Wrap(mappings.UnexpectedError, err).Code())
			}
		})
	}
}

func TestInitializeWithoutALibraryReportsACatalogError(t *testing.T) {
	app, _ := openSharedProfile(t)
	err := app.Initialize(context.Background(), nil)
	assert.Equal(t, mappings.LibraryEmptyInvalidError.Code, apperrors.Wrap(mappings.UnexpectedError, err).Code())
}
