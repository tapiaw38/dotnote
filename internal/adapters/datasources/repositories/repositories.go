package repositories

import (
	"dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/datasources/documentfiles"
	"dotnote/internal/adapters/datasources/localapisettings"
	"dotnote/internal/adapters/datasources/markdownio"
	"dotnote/internal/adapters/datasources/profilefiles"
	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/datasources/templates"
)

type Repositories struct {
	Library     library.Repository
	Attachments attachments.Repository
	Profile     profilefiles.Repository
	Documents   documentfiles.Repository
	Scanner     markdownio.ScanRepository
	Exporter    markdownio.ExportRepository
	LocalAPI    localapisettings.Repository
	Templates   templates.Repository
}
