//go:build !android && !ios

package wailsadapter

import (
	"context"
	"io/fs"
	"sync"
	"time"

	"dotnote/internal/adapters/capturesocket"
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/platform/config"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/capture"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	contextTimeout = 2 * time.Second
	saveTimeout    = 4 * time.Second
)

type (
	CaptureAPI struct {
		usecases capture.Usecases
		ctx      context.Context
		mu       sync.Mutex
		title    string
		body     string
		saved    bool
	}

	SyncCaptureRequest struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
)

func NewCaptureAPI(usecases capture.Usecases) *CaptureAPI {
	return &CaptureAPI{usecases: usecases}
}

func RunCapture(assets fs.FS, icon []byte, profile config.Profile) error {
	factory := appcontext.NewFactory(nil, &integrations.Integrations{Capture: capturesocket.NewClient(profile.Dir)}, appcontext.Config{ProfileDir: profile.Dir})
	api := NewCaptureAPI(capture.NewUsecases(factory))
	return wails.Run(&options.App{
		Title:            "Quick note",
		Width:            460,
		Height:           260,
		MinWidth:         360,
		MinHeight:        180,
		Frameless:        true,
		BackgroundColour: options.NewRGBA(0, 0, 0, 0),
		AssetServer:      &assetserver.Options{Assets: assets},
		Linux:            &linux.Options{Icon: icon, WindowIsTranslucent: true},
		Bind:             []interface{}{api},
		OnStartup: func(ctx context.Context) {
			api.ctx = ctx
		},
		OnBeforeClose: func(context.Context) bool {
			api.flush()
			return false
		},
	})
}

func (a *CaptureAPI) GetContext() (*capture.GetCaptureContextOutput, error) {
	return respondOpen(nil, func(ctx context.Context) (*capture.GetCaptureContextOutput, apperrors.ApplicationError) {
		if a.usecases.GetCaptureContext == nil {
			return nil, apperrors.NewApplicationError(mappings.ServiceUnavailableError, nil)
		}
		ctx, cancel := context.WithTimeout(ctx, contextTimeout)
		defer cancel()
		return a.usecases.GetCaptureContext.Execute(ctx, capture.GetCaptureContextInput{})
	})
}

func (a *CaptureAPI) Sync(request SyncCaptureRequest) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.title, a.body = request.Title, request.Body
}

func (a *CaptureAPI) flush() (*capture.SubmitQuickNoteOutput, error) {
	a.mu.Lock()
	title, body, saved := a.title, a.body, a.saved
	a.mu.Unlock()
	if saved || title == "" && body == "" {
		return &capture.SubmitQuickNoteOutput{Data: capture.QuickNoteOutputData{Discarded: true}}, nil
	}
	output, err := respondOpen(nil, func(ctx context.Context) (*capture.SubmitQuickNoteOutput, apperrors.ApplicationError) {
		if a.usecases.SubmitQuickNote == nil {
			return nil, apperrors.NewApplicationError(mappings.ServiceUnavailableError, nil)
		}
		ctx, cancel := context.WithTimeout(ctx, saveTimeout)
		defer cancel()
		return a.usecases.SubmitQuickNote.Execute(ctx, capture.SubmitQuickNoteInput{Title: title, Body: body})
	})
	if err != nil {
		return nil, err
	}
	a.markSaved()
	return output, nil
}

func (a *CaptureAPI) markSaved() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.saved = true
}

func (a *CaptureAPI) Save() (*capture.SubmitQuickNoteOutput, error) {
	return a.flush()
}

func (a *CaptureAPI) Close() error {
	if _, err := a.flush(); err != nil {
		return err
	}
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
	return nil
}

func (a *CaptureAPI) CloseWithoutSaving() {
	a.markSaved()
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
}
