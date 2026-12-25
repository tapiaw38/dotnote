package mcpserver_test

import (
	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/usecases/library/librarytest"
)

func testLibrary(app *bootstrap.Context) *librarytest.Service {
	return librarytest.Wrap(app.Repositories.Library, app.Usecases.Library)
}
