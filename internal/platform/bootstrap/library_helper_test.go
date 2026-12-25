package bootstrap

import (
	"dotnote/internal/usecases/library/librarytest"
)

func testLibrary(app *Context) *librarytest.Service {
	return librarytest.Wrap(app.Repositories.Library, app.Usecases.Library)
}
