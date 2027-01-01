//go:build !android && !ios

package wailsadapter

import (
	"context"
	"time"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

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
