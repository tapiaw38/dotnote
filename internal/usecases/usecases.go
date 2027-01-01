package usecases

import (
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/account"
	"dotnote/internal/usecases/agent"
	"dotnote/internal/usecases/aiassistant"
	"dotnote/internal/usecases/attachments"
	"dotnote/internal/usecases/backups"
	"dotnote/internal/usecases/capture"
	"dotnote/internal/usecases/codelinks"
	"dotnote/internal/usecases/foldersync"
	"dotnote/internal/usecases/htmlexport"
	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/libraryio"
	"dotnote/internal/usecases/localapi"
	"dotnote/internal/usecases/markdown"
	"dotnote/internal/usecases/profiledata"
	"dotnote/internal/usecases/publish"
	"dotnote/internal/usecases/shortcuts"
	"dotnote/internal/usecases/terminal"
	"dotnote/internal/usecases/webpage"
)

type Usecases struct {
	Account     account.Usecases
	Library     library.Usecases
	Profile     profiledata.Usecases
	Attachments attachments.Usecases
	LocalAPI    localapi.Usecases
	FolderSync  foldersync.Usecases
	Agent       agent.Usecases
	AI          aiassistant.Usecases
	Publish     publish.Usecases
	HTMLExport  htmlexport.Usecases
	Capture     capture.Usecases
	CodeLinks   codelinks.Usecases
	Backups     backups.Usecases
	LibraryIO   libraryio.Usecases
	Markdown    markdown.Usecases
	Shortcuts   shortcuts.Usecases
	WebPage     webpage.Usecases
	Terminal    terminal.Usecases
}

func NewUsecases(contextFactory appcontext.Factory) Usecases {
	return Usecases{
		Account:     account.NewUsecases(contextFactory),
		Library:     library.NewUsecases(contextFactory),
		Profile:     profiledata.NewUsecases(contextFactory),
		Attachments: attachments.NewUsecases(contextFactory),
		LocalAPI:    localapi.NewUsecases(contextFactory),
		FolderSync:  foldersync.NewUsecases(contextFactory),
		Agent:       agent.NewUsecases(contextFactory),
		AI:          aiassistant.NewUsecases(contextFactory),
		Publish:     publish.NewUsecases(contextFactory),
		HTMLExport:  htmlexport.NewUsecases(contextFactory),
		Capture:     capture.NewUsecases(contextFactory),
		CodeLinks:   codelinks.NewUsecases(contextFactory),
		Backups:     backups.NewUsecases(contextFactory),
		LibraryIO:   libraryio.NewUsecases(contextFactory),
		Markdown:    markdown.NewUsecases(contextFactory),
		Shortcuts:   shortcuts.NewUsecases(contextFactory),
		WebPage:     webpage.NewUsecases(contextFactory),
		Terminal:    terminal.NewUsecases(contextFactory),
	}
}
