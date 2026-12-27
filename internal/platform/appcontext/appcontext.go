package appcontext

import (
	"time"

	"dotnote/internal/adapters/datasources/repositories"
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/platform/libraryfile"
	"dotnote/internal/usecases/agent/bridge"
	aiengine "dotnote/internal/usecases/aiassistant/engine"
	backups "dotnote/internal/usecases/backups/engine"
	foldersync "dotnote/internal/usecases/foldersync/engine"
)

type (
	Context struct {
		Repositories *repositories.Repositories
		Integrations *integrations.Integrations
		Config       Config
		FolderSync   foldersync.Engine
		Agent        bridge.Engine
		AI           aiengine.Engine
		Backups      backups.Engine
	}

	Config struct {
		ProfileDir string
		Now        func() time.Time
	}

	Option func(*Context)

	Factory func(...Option) *Context
)

func (c *Context) OwnsLibraryFile(path string) bool {
	return libraryfile.Owns(c.Config.ProfileDir, path)
}

func WithBackups(engine backups.Engine) Option {
	return func(c *Context) { c.Backups = engine }
}

func WithAI(engine aiengine.Engine) Option {
	return func(c *Context) { c.AI = engine }
}

func WithAgent(engine bridge.Engine) Option {
	return func(c *Context) { c.Agent = engine }
}

func WithFolderSync(engine foldersync.Engine) Option {
	return func(c *Context) { c.FolderSync = engine }
}

func NewFactory(stores *repositories.Repositories, clients *integrations.Integrations, config Config, defaults ...Option) Factory {
	if config.Now == nil {
		config.Now = time.Now
	}
	shared := Context{Repositories: stores, Integrations: clients, Config: config}
	for _, option := range defaults {
		option(&shared)
	}
	return func(options ...Option) *Context {
		scoped := shared
		for _, option := range options {
			option(&scoped)
		}
		return &scoped
	}
}
