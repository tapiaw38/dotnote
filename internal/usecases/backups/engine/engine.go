package engine

import (
	"context"

	"dotnote/internal/domain"
)

//go:generate mockgen -source=engine.go -destination=mocks/engine_mock.go -package=mocks

type (
	Engine interface {
		Create(ctx context.Context, path string, replace bool) error
		Read(ctx context.Context, path string) (*domain.Library, error)
		Restore(ctx context.Context, path, profile string) (string, error)
		Get() AutomaticStatus
		Apply(folder string) (AutomaticStatus, error)
		Disable() (AutomaticStatus, error)
		Now() AutomaticStatus
		Restored()
	}

	Backups struct {
		*Service
		*Automatic
	}
)
