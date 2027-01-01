package engine_test

import (
	"dotnote/internal/adapters/integrations/synccloud/memory"
	"dotnote/internal/usecases/cloudsync/engine"
)

func itemsClient(server *memory.Server) engine.Client {
	return engine.AdaptClient(server.Client())
}
