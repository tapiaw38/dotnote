package errors_test

import (
	"bytes"
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"log"
	"os"
	"testing"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAsApplication(t *testing.T) {
	tests := map[string]struct {
		input error
		code  string
		json  string
	}{
		"when the error is unknown": {
			input: stderrors.New("secret value"),
			code:  "common:internal:internal",
			json:  `{"code":"common:internal:internal","message":"An unexpected error occurred."}`,
		},
		"when the error is already an application error": {
			input: fmt.Errorf("wrapped: %w", apperrors.NewApplicationError(mappings.ProfileAccessLockedError, nil)),
			code:  "profile:access:locked",
			json:  `{"code":"profile:access:locked","message":"Another Dotnote process is using this profile."}`,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := apperrors.AsApplication(tc.input)
			encoded, err := json.Marshal(got)
			require.NoError(t, err)
			assert.Equal(t, tc.code, got.Code())
			assert.JSONEq(t, tc.json, string(encoded))
			assert.NotContains(t, got.Error(), "secret")
		})
	}
}

func TestWrapNil(t *testing.T) {
	assert.Nil(t, apperrors.AsApplication(nil))
}

func TestApplicationError_Log(t *testing.T) {
	var output bytes.Buffer
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	apperrors.NewApplicationError(mappings.ProfileDocumentReadError, stderrors.New("disk failed")).
		AddExtraFields(map[string]any{"document": "ui-state.json"}).
		Log(context.Background())
	assert.Contains(t, output.String(), `error code=profile:read:internal cause="disk failed" document=ui-state.json`)
}
