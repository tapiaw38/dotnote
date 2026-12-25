package globalhotkeys

import (
	"context"

	"dotnote/internal/adapters/globalshortcuts"
)

//go:generate mockgen -source=registrar.go -destination=mocks/registrar_mock.go -package=mocks

type Registrar interface {
	Status() globalshortcuts.Status
	Register(ctx context.Context, showHide, quickNote string) (globalshortcuts.Status, error)
}
