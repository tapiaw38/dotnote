package bootstrap

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"dotnote/internal/adapters/commandhandler"
	"dotnote/internal/adapters/datasources/profilefiles"
	"dotnote/internal/adapters/datasources/repositories"
	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/datasources/terminalsettings"
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/adapters/integrations/indexstatus"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/platform/config"
	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/terminal"
)

var ErrProfileNotInitialized = errors.New("Open Dotnote with this profile once before using terminal commands.")

func OpenCommand(ctx context.Context, profile config.Profile) (commandhandler.Handler, func() error, error) {
	info, err := os.Stat(filepath.Join(profile.Dir, "library.sqlite"))
	if errors.Is(err, os.ErrNotExist) || (err == nil && (info.IsDir() || info.Size() == 0)) {
		return commandhandler.Handler{}, nil, ErrProfileNotInitialized
	}
	if err != nil {
		return commandhandler.Handler{}, nil, err
	}
	settings := terminalsettings.New(profile.Dir)
	enabled, err := settings.Load()
	if err != nil {
		return commandhandler.Handler{}, nil, err
	}
	if !enabled {
		return commandhandler.Handler{}, nil, errors.New("Enable terminal commands in Preferences → Integrations.")
	}
	repo, err := libraryrepo.OpenRepository(ctx, profile.Dir, notesPath(profile))
	if err != nil {
		return commandhandler.Handler{}, nil, err
	}
	stores := &repositories.Repositories{Library: repo, Terminal: settings, Profile: profilefiles.New(profile.Dir)}
	clients := &integrations.Integrations{IndexStatus: indexstatus.NewMonitor()}
	factory := appcontext.NewFactory(stores, clients, appcontext.Config{ProfileDir: profile.Dir})
	return commandhandler.Handler{Library: library.NewUsecases(factory), Terminal: terminal.NewUsecases(factory)}, repo.Close, nil
}
