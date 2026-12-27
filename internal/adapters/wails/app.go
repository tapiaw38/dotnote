package wailsadapter

import (
	"context"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"io/fs"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	assetsadapter "dotnote/internal/adapters/assets"
	"dotnote/internal/adapters/capturesocket"
	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/platform/config"
	"dotnote/internal/usecases/capture"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	profile         string
	ctx             context.Context
	configProfile   config.Profile
	profileLock     *os.File
	profileLockErr  error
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
	captureHost     *capturesocket.Host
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

func Run(assets fs.FS, icon []byte, profile config.Profile) error {
	if err := config.CheckElectronLock(profile.Dir); err != nil {
		return err
	}
	if profile.LegacyDir != "" {
		if _, err := os.Stat(profile.Dir); os.IsNotExist(err) {
			if err := config.CheckElectronLock(profile.LegacyDir); err != nil {
				return err
			}
		}
	}
	lock, lockErr := profile.TryAcquireLock()
	if lockErr == nil {
		if err := profile.MigrateLegacy(); err != nil {
			lockErr = err
		}
	}
	application := bootstrap.New(profile)
	app := New(profile.Dir)
	application.Integrations.IndexStatus.SetListener(func(message string) {
		if app.ctx != nil {
			runtime.EventsEmit(app.ctx, "index:disabled", message)
		}
	})
	app.configProfile = profile
	access := &profileAccess{unavailable: lockErr != nil}
	app.profileLock, app.profileLockErr, app.profileAccess = lock, lockErr, access
	app.attachmentAPI = newAttachmentAPI(application.Usecases.Attachments, access)
	app.backupAPI = newBackupAPI(application.Usecases.Backups, application.AutomaticBackup, access)
	app.dialogAPI = newDialogAPI(access)
	app.agentAPI = newAgentAPI(application.Usecases.Agent, application.Agents, application.AgentSocket, access)
	shortcutsService := application.Shortcuts
	shortcutsService.SetHandlers(app.toggleWindow, app.spawnCapture)
	app.shortcutsAPI = newShortcutsAPI(application.Usecases.Shortcuts, access)
	app.exportAPI = newExportAPI(application.Usecases.HTMLExport, access)
	app.publishAPI = newPublishAPI(application.Usecases.Publish, access)
	application.LocalAPI.SetOnChange(func() {
		if app.ctx != nil {
			runtime.EventsEmit(app.ctx, "library:changed")
		}
	})
	app.localAPIServer = application.LocalAPI
	app.httpAPI = newHTTPAPI(application.Usecases.LocalAPI, access)
	app.automaticBackup = application.AutomaticBackup
	app.folderSync = application.FolderSync
	if lock != nil {
		defer lock.Close()
	}
	defer func() { _ = application.Close() }()
	if lock != nil {
		app.captureHost = capturesocket.NewHost(profile.Dir, application.Usecases.Capture, app.captureNotebookGet, func(saved capture.SaveQuickNoteOutput) {
			if app.ctx != nil {
				runtime.EventsEmit(app.ctx, "capture:saved", saved.Data.Note)
			}
		})
		_ = app.captureHost.Start()
		defer app.captureHost.Stop()
	}
	if lock != nil {
		defer shortcutsService.Close()
	}
	return wails.Run(&options.App{
		Title:                    "Dotnote",
		Width:                    1053,
		Height:                   760,
		MinWidth:                 720,
		MinHeight:                480,
		Frameless:                true,
		BackgroundColour:         options.NewRGBA(0, 0, 0, 0),
		AssetServer:              &assetserver.Options{Assets: assets, Handler: assetsadapter.NewMediaHandler(application.Repositories.Attachments, application.FolderSync)},
		EnableDefaultContextMenu: false,
		DragAndDrop:              &options.DragAndDrop{EnableFileDrop: true},
		Linux:                    &linux.Options{Icon: icon, WindowIsTranslucent: true},
		Bind:                     []interface{}{app, newLibraryAPI(application.Usecases.Library, access), newSettingsAPI(application.Usecases.Profile, access), newUIStateAPI(application.Usecases.Profile, access), newMarkdownAPI(application.Usecases.Markdown, access), app.attachmentAPI, newLibraryIOAPI(application.Usecases.LibraryIO, access), app.backupAPI, newFolderSyncAPI(application.Usecases.FolderSync, access), newAIAPI(application.Usecases.AI, access), app.dialogAPI, app.agentAPI, app.shortcutsAPI, app.exportAPI, app.publishAPI, app.httpAPI, newWebPageAPI(application.Usecases.WebPage, access), NewCaptureAPI(capture.Usecases{})},
		OnStartup:                app.startup,
		OnBeforeClose:            app.beforeClose,
		OnShutdown:               app.shutdown,
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId:               profile.InstanceID(),
			OnSecondInstanceLaunch: app.focus,
		},
	})
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if a.profileAccess != nil {
		a.profileAccess.ctx = ctx
	}
	if a.attachmentAPI != nil {
		a.attachmentAPI.start(ctx)
	}
	if a.backupAPI != nil {
		a.backupAPI.start(ctx)
	}
	if a.agentAPI != nil {
		a.agentAPI.start(ctx)
	}
	if a.profileLockErr != nil {
		a.profileAccess.unavailable = true
		apperrors.NewApplicationError(mappings.ProfileAccessLockedError, a.profileLockErr).Log(ctx)
		a.showProfileError(ctx, mappings.ProfileAccessLockedError.Message)
		return
	}
	if _, err := a.configProfile.SnapshotFirstUse(); err != nil {
		a.profileLockErr = err
		a.profileAccess.unavailable = true
		apperrors.NewApplicationError(mappings.ProfileRecoveryError, err).Log(ctx)
		a.showProfileError(ctx, mappings.ProfileRecoveryError.Message)
		return
	}
	if a.folderSync != nil {
		a.folderSync.SetImportListener(func() {
			runtime.EventsEmit(ctx, "folder-sync:import")
		})
		a.folderSync.SetStateListener(func() {
			runtime.EventsEmit(ctx, "folder-sync:state")
		})
		a.folderSync.StartPolling(2 * time.Second)
	}
	if a.agentAPI != nil {
		a.agentAPI.restoreSaved()
	}
	if a.httpAPI != nil {
		a.httpAPI.restoreSaved()
	}
	if a.hasCLIFlag("--quick-note") {
		go func() {
			time.Sleep(400 * time.Millisecond)
			a.spawnCapture()
		}()
	}
}

func (a *App) showProfileError(ctx context.Context, message string) {
	_, _ = runtime.MessageDialog(ctx, runtime.MessageDialogOptions{Type: runtime.ErrorDialog, Title: "Dotnote", Message: message})
}

func (a *App) beforeClose(context.Context) bool {
	if a.folderSync != nil {
		a.folderSync.StopPolling()
	}
	if a.automaticBackup != nil {
		a.automaticBackup.Flush()
	}
	return false
}
func (a *App) shutdown(context.Context) {
	if a.agentAPI != nil {
		a.agentAPI.shutdown()
	}
	if a.localAPIServer != nil {
		_ = a.localAPIServer.Stop()
	}
	if a.folderSync != nil {
		a.folderSync.StopPolling()
	}
	if a.automaticBackup != nil {
		a.automaticBackup.Flush()
	}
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

func (a *App) spawnCapture() {
	if a.profile == "" {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	cmd := exec.Command(exe, "--capture", "--user-data-dir", a.profile)
	if err := cmd.Start(); err != nil {
		return
	}
	go func() { _ = cmd.Wait() }()
}

func (a *App) toggleWindow() {
	if a.ctx == nil {
		return
	}
	if a.windowHidden {
		a.windowHidden = false
		runtime.WindowUnminimise(a.ctx)
		runtime.WindowShow(a.ctx)
	} else {
		a.windowHidden = true
		runtime.WindowHide(a.ctx)
	}
}

func (a *App) focus(data options.SecondInstanceData) {
	if a.ctx == nil {
		return
	}
	quick := false
	toggle := false
	for _, arg := range data.Args {
		if arg == "--quick-note" {
			quick = true
		}
		if arg == "--toggle-window" {
			toggle = true
		}
	}
	if toggle {
		a.toggleWindow()
	}
	if quick {
		a.spawnCapture()
	}
	if !quick && !toggle {
		a.windowHidden = false
		runtime.WindowUnminimise(a.ctx)
		runtime.WindowShow(a.ctx)
	}
}
