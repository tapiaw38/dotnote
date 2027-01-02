package wailsadapter

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/cloudsync"
)

type CloudSyncAPI struct {
	usecases cloudsync.Usecases
	access   *profileAccess
}

type ConfirmSyncSetupRequest struct {
	LastGroup string `json:"lastGroup"`
}
type JoinSyncRequest struct {
	Code string `json:"code"`
}

func NewCloudSyncAPI(usecases cloudsync.Usecases) *CloudSyncAPI {
	return newCloudSyncAPI(usecases, &profileAccess{})
}

func newCloudSyncAPI(usecases cloudsync.Usecases, access *profileAccess) *CloudSyncAPI {
	return &CloudSyncAPI{usecases: usecases, access: access}
}

func (a *CloudSyncAPI) GetSyncStatus() (*cloudsync.GetSyncStatusOutput, error) {
	return respond(a.access, func(ctx context.Context) (*cloudsync.GetSyncStatusOutput, apperrors.ApplicationError) {
		return a.usecases.GetStatus.Execute(ctx, cloudsync.GetSyncStatusInput{})
	})
}
func (a *CloudSyncAPI) StartSyncSetup() (*cloudsync.StartSyncSetupOutput, error) {
	return respond(a.access, func(ctx context.Context) (*cloudsync.StartSyncSetupOutput, apperrors.ApplicationError) {
		return a.usecases.StartSetup.Execute(ctx, cloudsync.StartSyncSetupInput{})
	})
}
func (a *CloudSyncAPI) ConfirmSyncSetup(request ConfirmSyncSetupRequest) (*cloudsync.ConfirmSyncSetupOutput, error) {
	return respond(a.access, func(ctx context.Context) (*cloudsync.ConfirmSyncSetupOutput, apperrors.ApplicationError) {
		return a.usecases.ConfirmSetup.Execute(ctx, cloudsync.ConfirmSyncSetupInput{LastGroup: request.LastGroup})
	})
}
func (a *CloudSyncAPI) JoinSync(request JoinSyncRequest) (*cloudsync.JoinSyncOutput, error) {
	return respond(a.access, func(ctx context.Context) (*cloudsync.JoinSyncOutput, apperrors.ApplicationError) {
		return a.usecases.Join.Execute(ctx, cloudsync.JoinSyncInput{Code: request.Code})
	})
}
func (a *CloudSyncAPI) ResumeSync() (*cloudsync.ResumeSyncOutput, error) {
	return respond(a.access, func(ctx context.Context) (*cloudsync.ResumeSyncOutput, apperrors.ApplicationError) {
		return a.usecases.Resume.Execute(ctx, cloudsync.ResumeSyncInput{})
	})
}
func (a *CloudSyncAPI) CancelSyncSetup() (*cloudsync.CancelSyncSetupOutput, error) {
	return respond(a.access, func(ctx context.Context) (*cloudsync.CancelSyncSetupOutput, apperrors.ApplicationError) {
		return a.usecases.CancelSetup.Execute(ctx, cloudsync.CancelSyncSetupInput{})
	})
}
func (a *CloudSyncAPI) SyncNow() (*cloudsync.SyncNowOutput, error) {
	return respond(a.access, func(ctx context.Context) (*cloudsync.SyncNowOutput, apperrors.ApplicationError) {
		return a.usecases.SyncNow.Execute(ctx, cloudsync.SyncNowInput{})
	})
}
func (a *CloudSyncAPI) ShowSyncRecoveryCode() (*cloudsync.ShowSyncRecoveryCodeOutput, error) {
	return respond(a.access, func(ctx context.Context) (*cloudsync.ShowSyncRecoveryCodeOutput, apperrors.ApplicationError) {
		return a.usecases.ShowCode.Execute(ctx, cloudsync.ShowSyncRecoveryCodeInput{})
	})
}
func (a *CloudSyncAPI) DisableSync() (*cloudsync.DisableSyncOutput, error) {
	return respond(a.access, func(ctx context.Context) (*cloudsync.DisableSyncOutput, apperrors.ApplicationError) {
		return a.usecases.Disable.Execute(ctx, cloudsync.DisableSyncInput{})
	})
}
func (a *CloudSyncAPI) DeleteCloudCopy() (*cloudsync.DeleteCloudCopyOutput, error) {
	return respond(a.access, func(ctx context.Context) (*cloudsync.DeleteCloudCopyOutput, apperrors.ApplicationError) {
		return a.usecases.DeleteRemote.Execute(ctx, cloudsync.DeleteCloudCopyInput{})
	})
}
func (a *CloudSyncAPI) SetSyncImageCompression(enabled bool) (*cloudsync.SetSyncImageCompressionOutput, error) {
	return respond(a.access, func(ctx context.Context) (*cloudsync.SetSyncImageCompressionOutput, apperrors.ApplicationError) {
		return a.usecases.SetImages.Execute(ctx, cloudsync.SetSyncImageCompressionInput{Enabled: enabled})
	})
}
func (a *CloudSyncAPI) ListUnusedImages() (*cloudsync.ListUnusedImagesOutput, error) {
	return respond(a.access, func(ctx context.Context) (*cloudsync.ListUnusedImagesOutput, apperrors.ApplicationError) {
		return a.usecases.ListUnused.Execute(ctx, cloudsync.ListUnusedImagesInput{})
	})
}
func (a *CloudSyncAPI) DeleteUnusedImages(items []cloudsync.UnusedImageRef) (*cloudsync.DeleteUnusedImagesOutput, error) {
	return respond(a.access, func(ctx context.Context) (*cloudsync.DeleteUnusedImagesOutput, apperrors.ApplicationError) {
		return a.usecases.DeleteUnused.Execute(ctx, cloudsync.DeleteUnusedImagesInput{Items: items})
	})
}
