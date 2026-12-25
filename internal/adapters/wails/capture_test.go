package wailsadapter

import (
	"testing"

	"dotnote/internal/usecases/capture"

	"github.com/stretchr/testify/assert"
)

func TestCaptureAPIWithoutACaptureProcessRejects(t *testing.T) {
	api := NewCaptureAPI(capture.Usecases{})
	const unavailable = `{"code":"common:service:internal","message":"This feature is not available."}`
	tests := map[string]func() error{
		"when asking for the context": func() error { _, err := api.GetContext(); return err },
		"when saving a note": func() error {
			api.Sync(SyncCaptureRequest{Title: "t"})
			_, err := api.Save()
			return err
		},
	}
	for name, call := range tests {
		t.Run(name, func(t *testing.T) {
			assert.EqualError(t, call(), unavailable)
		})
	}
}
