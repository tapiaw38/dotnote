package integrations

import (
	"dotnote/internal/adapters/integrations/agentsocket"
	"dotnote/internal/adapters/integrations/captureclient"
	"dotnote/internal/adapters/integrations/github"
	"dotnote/internal/adapters/integrations/globalhotkeys"
	"dotnote/internal/adapters/integrations/indexstatus"
	"dotnote/internal/adapters/integrations/keyring"
	"dotnote/internal/adapters/integrations/localapi"
	"dotnote/internal/adapters/integrations/pdf"
	"dotnote/internal/adapters/markdown"
)

type Integrations struct {
	IndexStatus     indexstatus.Monitor
	LocalAPI        localapi.Server
	LocalAPISecrets keyring.Secrets
	AgentSocket     agentsocket.Socket
	GitHub          github.Client
	GitHubSecrets   keyring.Secrets
	PDF             pdf.Printer
	Capture         captureclient.Client
	Renderer        markdown.Renderer
	Shortcuts       globalhotkeys.Registrar
}
