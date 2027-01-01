//go:build !android && !ios

package wailsadapter

import (
	"context"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/backups"
	"dotnote/internal/usecases/backups/engine"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type (
	BackupAPI struct {
		usecases  backups.Usecases
		access    *profileAccess
		automatic *engine.Automatic
	}

	CreateBackupRequest struct {
		Path    string `json:"path"`
		Replace bool   `json:"replace"`
	}

	ReadBackupRequest struct {
		Path string `json:"path"`
	}

	RestoreBackupRequest struct {
		Path string `json:"path"`
	}
)

func NewBackupAPI(usecases backups.Usecases) *BackupAPI {
	return newBackupAPI(usecases, nil, &profileAccess{})
}

func newBackupAPI(usecases backups.Usecases, automatic *engine.Automatic, access *profileAccess) *BackupAPI {
	return &BackupAPI{usecases: usecases, access: access, automatic: automatic}
}

func (a *BackupAPI) CreateBackup(request CreateBackupRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*backups.CreateBackupOutput, apperrors.ApplicationError) {
		return a.usecases.CreateBackup.Execute(ctx, backups.CreateBackupInput{Path: request.Path, Replace: request.Replace})
	})
	return err
}

func (a *BackupAPI) ReadBackup(request ReadBackupRequest) (*backups.ReadBackupOutput, error) {
	return respond(a.access, func(ctx context.Context) (*backups.ReadBackupOutput, apperrors.ApplicationError) {
		return a.usecases.ReadBackup.Execute(ctx, backups.ReadBackupInput{Path: request.Path})
	})
}

func (a *BackupAPI) RestoreBackup(request RestoreBackupRequest) (*backups.RestoreBackupOutput, error) {
	return respond(a.access, func(ctx context.Context) (*backups.RestoreBackupOutput, apperrors.ApplicationError) {
		return a.usecases.RestoreBackup.Execute(ctx, backups.RestoreBackupInput{Path: request.Path})
	})
}

func (a *BackupAPI) Get() (*backups.GetAutomaticBackupOutput, error) {
	return respond(a.access, func(ctx context.Context) (*backups.GetAutomaticBackupOutput, apperrors.ApplicationError) {
		return a.usecases.GetAutomaticBackup.Execute(ctx, backups.GetAutomaticBackupInput{})
	})
}

func (a *BackupAPI) Disable() (*backups.DisableAutomaticBackupOutput, error) {
	return respond(a.access, func(ctx context.Context) (*backups.DisableAutomaticBackupOutput, apperrors.ApplicationError) {
		return a.usecases.DisableAutomaticBackup.Execute(ctx, backups.DisableAutomaticBackupInput{})
	})
}

func (a *BackupAPI) Now() (*backups.RunAutomaticBackupOutput, error) {
	return respond(a.access, func(ctx context.Context) (*backups.RunAutomaticBackupOutput, apperrors.ApplicationError) {
		return a.usecases.RunAutomaticBackup.Execute(ctx, backups.RunAutomaticBackupInput{})
	})
}

func (a *BackupAPI) Choose() (*backups.ApplyAutomaticBackupOutput, error) {
	return respond(a.access, func(ctx context.Context) (*backups.ApplyAutomaticBackupOutput, apperrors.ApplicationError) {
		if a.access.ctx == nil {
			return nil, apperrors.NewApplicationError(mappings.DesktopNotReadyError, nil)
		}
		folder, err := runtime.OpenDirectoryDialog(a.access.ctx, runtime.OpenDialogOptions{Title: "Choose backup folder"})
		if err != nil {
			return nil, apperrors.NewApplicationError(mappings.BackupAutomaticError, err)
		}
		if folder != "" {
			return a.usecases.ApplyAutomaticBackup.Execute(ctx, backups.ApplyAutomaticBackupInput{Folder: folder})
		}
		current, appErr := a.usecases.GetAutomaticBackup.Execute(ctx, backups.GetAutomaticBackupInput{})
		if appErr != nil {
			return nil, appErr
		}
		return &backups.ApplyAutomaticBackupOutput{Data: current.Data}, nil
	})
}

func (a *BackupAPI) start(ctx context.Context) {
	if a.automatic == nil {
		return
	}
	a.automatic.SetListener(func(state engine.AutomaticStatus) {
		runtime.EventsEmit(ctx, "backup:state", backups.ToAutomaticStatusOutputData(state))
	})
	runtime.EventsEmit(ctx, "backup:state", backups.ToAutomaticStatusOutputData(a.automatic.Get()))
}
