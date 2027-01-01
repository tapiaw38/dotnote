//go:build !android && !ios

package wailsadapter

import (
	"context"

	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/platform/bootstrap/syncwiring"
	"dotnote/internal/usecases/cloudsync"
	"dotnote/internal/usecases/cloudsync/engine"
)

func (a *App) wireCloudSync(application *bootstrap.Context, profileDir string, accountAPI *AccountAPI, access *profileAccess) *CloudSyncAPI {
	identity := syncwiring.NewSession(application.Integrations.CloudAccount)
	a.syncEvents = &syncEvents{}
	a.cloudSync = cloudsync.NewService(application.Repositories.Library, engine.AdaptClient(application.Integrations.CloudStore), syncwiring.NewSecrets(profileDir, identity), identity, engine.RealClock{}, application.Repositories.Attachments, a.syncEvents.changed, a.syncEvents.status)
	accountAPI.onSessionChanged = a.cloudSync.NotifySession
	application.SetSyncEditListener(a.cloudSync.NotifyEdit)
	return newCloudSyncAPI(cloudsync.NewUsecases(a.cloudSync), access)
}

func (a *App) stopCloudSync() {
	if a.syncEvents != nil {
		a.syncEvents.set(nil)
	}
	if a.cloudSync != nil {
		a.cloudSync.Close()
	}
}

func (a *App) startCloudSync(ctx context.Context) {
	if a.syncEvents != nil {
		a.syncEvents.set(ctx)
	}
	if a.cloudSync != nil {
		a.cloudSync.Start()
	}
}
