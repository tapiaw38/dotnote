package integrations

import (
	"dotnote/internal/adapters/integrations/agentsocket"
	"dotnote/internal/adapters/integrations/captureclient"
	"dotnote/internal/adapters/integrations/cloudaccount"
	"dotnote/internal/adapters/integrations/codeeditor"
	"dotnote/internal/adapters/integrations/github"
	"dotnote/internal/adapters/integrations/globalhotkeys"
	"dotnote/internal/adapters/integrations/indexstatus"
	"dotnote/internal/adapters/integrations/keyring"
	"dotnote/internal/adapters/integrations/localapi"
	"dotnote/internal/adapters/integrations/pdf"
	"dotnote/internal/adapters/integrations/syncremote"
	"dotnote/internal/adapters/integrations/webpage"
	"dotnote/internal/adapters/markdown"
)

type Integrations struct {
	CloudAccount    cloudaccount.Session
	CloudStore      syncremote.Store
	IndexStatus     indexstatus.Monitor
	LocalAPI        localapi.Server
	LocalAPISecrets keyring.Secrets
	AgentSocket     agentsocket.Socket
	GitHub          github.Client
	GitHubSecrets   keyring.Secrets
	PDF             pdf.Printer
	Web             webpage.Client
	Capture         captureclient.Client
	CodeEditor      codeeditor.Launcher
	Renderer        markdown.Renderer
	Shortcuts       globalhotkeys.Registrar
}
