//go:build !android && !ios

package wailsadapter

import (
	"context"
	"os"
	"strings"
	"sync"
	"time"

	"dotnote/internal/adapters/capturesocket"
	"dotnote/internal/usecases/cloudsync"
)

type App struct {
	profile         string
	ctx             context.Context
	profileLock     *os.File
	profileLockErr  error
	recoveryErr     error
	profileAccess   *profileAccess
	attachmentAPI   *AttachmentAPI
	backupAPI       *BackupAPI
	dialogAPI       *DialogAPI
	agentAPI        *AgentAPI
	shortcutsAPI    *ShortcutsAPI
	exportAPI       *ExportAPI
	publishAPI      *PublishAPI
	httpAPI         *HTTPAPI
	localAPIServer  interface{ Stop() error }
	cloudSync       *cloudsync.Service
	syncEvents      *syncEvents
	captureHost     *capturesocket.Host
	noteLinks       noteLinkQueue
	captureMu       sync.Mutex
	captureNotebook *string
	windowHidden    bool
	automaticBackup interface{ Flush() }
	folderSync      interface {
		StartPolling(time.Duration)
		StopPolling()
		SetImportListener(func())
		SetStateListener(func())
	}
}

func New(profile string) *App {
	return &App{profile: profile}
}

func (a *App) ProfilePath() string {
	return a.profile
}

func (a *App) hasCLIFlag(flag string) bool {
	for _, arg := range os.Args[1:] {
		if arg == flag {
			return true
		}
	}
	return false
}

func (a *App) captureNotebookGet() *string {
	a.captureMu.Lock()
	defer a.captureMu.Unlock()
	if a.captureNotebook == nil {
		return nil
	}
	copy := *a.captureNotebook
	return &copy
}

type (
	SetCaptureNotebookRequest struct {
		NotebookID *string `json:"notebookId"`
	}

	SetDragTextRequest struct {
		Text string `json:"text"`
	}
)

func (a *App) SetCaptureNotebook(request SetCaptureNotebookRequest) {
	id := request.NotebookID
	a.captureMu.Lock()
	defer a.captureMu.Unlock()
	if id == nil || strings.TrimSpace(*id) == "" {
		a.captureNotebook = nil
		return
	}
	copy := *id
	a.captureNotebook = &copy
}
