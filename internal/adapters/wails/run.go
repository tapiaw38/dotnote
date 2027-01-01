package wailsadapter

import (
	"context"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"io/fs"
	"log"
	"os"
	"time"

	assetsadapter "dotnote/internal/adapters/assets"
	"dotnote/internal/adapters/capturesocket"
	"dotnote/internal/adapters/commandhandler"
	"dotnote/internal/adapters/commandsocket"
	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/platform/config"
	"dotnote/internal/usecases/capture"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func Run(assets fs.FS, icon []byte, profile config.Profile, initial ...string) error {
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
	session := bootstrap.Open(profile)
	profile, application, lock := session.Profile, session.Context, session.Lock
	app := New(profile.Dir)
	if len(initial) > 0 && initial[0] != "" {
		app.receiveNoteLink(initial[0])
	}
	application.Integrations.IndexStatus.SetListener(func(message string) {
		if app.ctx != nil {
			runtime.EventsEmit(app.ctx, "index:disabled", message)
		}
	})
	access := &profileAccess{unavailable: session.LockError != nil || session.RecoveryError != nil}
	app.profileLock, app.profileLockErr, app.recoveryErr, app.profileAccess = lock, session.LockError, session.RecoveryError, access
	app.attachmentAPI = newAttachmentAPI(application.Usecases.Attachments, access)
	app.backupAPI = newBackupAPI(application.Usecases.Backups, application.AutomaticBackup, access)
	app.dialogAPI = newDialogAPI(access)
	app.agentAPI = newAgentAPI(application.Usecases.Agent, application.Agents, application.AgentSocket, access)
	shortcutsService := application.Shortcuts
	shortcutsService.SetHandlers(app.toggleWindow, app.spawnCapture)
	app.shortcutsAPI = newShortcutsAPI(application.Usecases.Shortcuts, access)
	app.exportAPI = newExportAPI(application.Usecases.HTMLExport, access)
	app.publishAPI = newPublishAPI(application.Usecases.Publish, access)
	accountAPI := newAccountAPI(application.Usecases.Account, access)
	cloudSyncAPI := app.wireCloudSync(application, profile.Dir, accountAPI, access)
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
	defer app.cloudSync.Close()
	if lock != nil && session.LockError == nil && session.RecoveryError == nil {
		handler := commandhandler.Handler{Library: application.Usecases.Library, Terminal: application.Usecases.Terminal, OnChange: func() {
			if app.ctx != nil {
				runtime.EventsEmit(app.ctx, "library:changed")
			}
		}}
		host := commandsocket.NewHost(profile.Dir, handler)
		if startCommandHost(host, func() { log.Print("Terminal command socket unavailable.") }) {
			defer host.Stop()
		}
	}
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
		Bind:                     []interface{}{app, newLibraryAPI(application.Usecases.Library, access), newSettingsAPI(application.Usecases.Profile, access), newUIStateAPI(application.Usecases.Profile, access), newMarkdownAPI(application.Usecases.Markdown, access), app.attachmentAPI, newLibraryIOAPI(application.Usecases.LibraryIO, access), app.backupAPI, newFolderSyncAPI(application.Usecases.FolderSync, access), newCodeLinksAPI(application.Usecases.CodeLinks.Folder, application.Usecases.CodeLinks.Editor, access), newAIAPI(application.Usecases.AI, access), accountAPI, cloudSyncAPI, app.dialogAPI, app.agentAPI, app.shortcutsAPI, app.exportAPI, app.publishAPI, app.httpAPI, newWebPageAPI(application.Usecases.WebPage, access), newTerminalAPI(application.Usecases.Terminal, access), NewCaptureAPI(capture.Usecases{})},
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
	if a.recoveryErr != nil {
		apperrors.NewApplicationError(mappings.ProfileRecoveryError, a.recoveryErr).Log(ctx)
		a.showProfileError(ctx, mappings.ProfileRecoveryError.Message)
		return
	}
	a.startCloudSync(ctx)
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
	a.stopCloudSync()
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
