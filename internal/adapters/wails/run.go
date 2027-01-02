//go:build !android && !ios

package wailsadapter

import (
	"context"
	"io/fs"
	"log"
	"os"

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
		AssetServer:              &assetserver.Options{Assets: assets, Handler: mediaHandler(application)},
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

func mediaHandler(application *bootstrap.Context) *assetsadapter.MediaHandler {
	handler := assetsadapter.NewMediaHandler(application.Repositories.Attachments, application.FolderSync)
	handler.UseAliases(func(sourceID string) (string, bool, error) {
		return application.Repositories.Library.AttachmentAlias(context.Background(), sourceID)
	})
	return handler
}
