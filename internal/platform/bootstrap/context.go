package bootstrap

import (
	"context"
	"os"
	"time"

	"dotnote/internal/adapters/agentunix"
	"dotnote/internal/adapters/datasources/agentsettings"
	"dotnote/internal/adapters/datasources/aisettings"
	attachmentsRepo "dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/datasources/backupfiles"
	"dotnote/internal/adapters/datasources/cloudsettings"
	"dotnote/internal/adapters/datasources/documentfiles"
	foldersyncstore "dotnote/internal/adapters/datasources/foldersync"
	"dotnote/internal/adapters/datasources/gitrepo"
	"dotnote/internal/adapters/datasources/localapisettings"
	"dotnote/internal/adapters/datasources/markdownio"
	"dotnote/internal/adapters/datasources/profilefiles"
	"dotnote/internal/adapters/datasources/repositories"
	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/adapters/datasources/terminalsettings"
	"dotnote/internal/adapters/desktop"
	"dotnote/internal/adapters/globalshortcuts"
	"dotnote/internal/adapters/httpapi"
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/adapters/integrations/aiprovider"
	"dotnote/internal/adapters/integrations/authapi"
	"dotnote/internal/adapters/integrations/cloudaccount"
	"dotnote/internal/adapters/integrations/codeeditor"
	"dotnote/internal/adapters/integrations/coreapi"
	"dotnote/internal/adapters/integrations/github"
	"dotnote/internal/adapters/integrations/indexstatus"
	keyringstore "dotnote/internal/adapters/integrations/keyring"
	"dotnote/internal/adapters/integrations/pdf"
	"dotnote/internal/adapters/integrations/synccloud"
	"dotnote/internal/adapters/integrations/webpage"
	"dotnote/internal/adapters/markdown"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/platform/bootstrap/syncwiring"
	"dotnote/internal/platform/config"
	"dotnote/internal/usecases"
	"dotnote/internal/usecases/agent/bridge"
	"dotnote/internal/usecases/agent/core"
	aiengine "dotnote/internal/usecases/aiassistant/engine"
	backups "dotnote/internal/usecases/backups/engine"
	"dotnote/internal/usecases/cleanup"
	engine "dotnote/internal/usecases/foldersync/engine"
	libraryusecases "dotnote/internal/usecases/library"
)

type Context struct {
	Usecases        usecases.Usecases
	Shortcuts       *globalshortcuts.Service
	Repositories    *repositories.Repositories
	Integrations    *integrations.Integrations
	AutomaticBackup *backups.Automatic
	FolderSync      *engine.Service
	Agents          *bridge.Service
	AgentSocket     *agentunix.Server
	LocalAPI        *httpapi.Server
	syncObserver    *syncwiring.Observer
	cleanup         *cleanup.Scheduler
}

func build(profile config.Profile, library libraryrepo.Repository) *Context {
	observer := syncwiring.New(library)
	library = observer
	files := attachmentsRepo.New(profile.Dir)
	cited := attachmentsRepo.NewCited(files, func(sourceID string) (string, bool, error) {
		return library.AttachmentAlias(context.Background(), sourceID)
	})
	stores := &repositories.Repositories{
		Library:     library,
		Attachments: files,
		Profile:     profilefiles.New(profile.Dir),
		Documents:   documentfiles.New(),
		Scanner:     markdownio.NewScanner(),
		Exporter:    markdownio.NewExporter(cited),
		LocalAPI:    localapisettings.New(profile.Dir),
		Templates:   templates.NewRepository(),
		Terminal:    terminalsettings.New(profile.Dir),
		Cloud:       cloudsettings.New(profile.Dir),
	}
	localAPI := httpapi.NewServer()
	shortcutsService := globalshortcuts.New(profile.Dir)
	clients := &integrations.Integrations{
		IndexStatus:     indexstatus.NewMonitor(),
		LocalAPI:        localAPI,
		LocalAPISecrets: keyringstore.NewNamed("dotnote-http", profile.Dir),
		GitHub:          github.NewClient(nil, github.DefaultBaseURL),
		GitHubSecrets:   keyringstore.NewNamed("dotnote-github", profile.Dir),
		PDF:             pdf.NewPrinter(desktop.PrintHTMLToPDF, desktop.ErrPDFBrowserMissing),
		Web:             webpage.NewClient(webpage.Options{}),
		Renderer:        markdown.New(),
		Shortcuts:       shortcutsService,
		CodeEditor:      codeeditor.New(),
	}
	folderSyncService := engine.New(library, markdownio.NewScanner(), foldersyncstore.New(profile.Dir), gitrepo.Reader{})
	agentBridge := bridge.New(bridge.NewLibrary(library), agentsettings.New(profile.Dir), agentunix.SocketPath(profile.Dir))
	agentSocket := agentunix.New(profile.Dir)
	clients.AgentSocket = agentSocket
	backupService := backups.New(library, backupfiles.New(), stores.Attachments)
	cleaner := cleanup.NewScheduler(cleanup.New(library, stores.Attachments, backupService, agentBridge, time.Now), cleanup.ScanInterval)
	observer.SetCleanupListener(cleaner.Changed)
	automaticBackup := backups.NewAutomatic(profile.Dir, backupService, backupfiles.New(), 650*time.Millisecond)
	endpoints, _ := stores.Cloud.Load()
	cloudSession := cloudaccount.New(authapi.NewClient(nil), coreapi.NewClient(nil), keyringstore.NewNamed("dotnote-cloud", profile.Dir), endpoints)
	clients.CloudAccount = cloudSession
	clients.CloudStore = synccloud.NewHTTPClient(cloudSession, nil)
	aiService := aiengine.New(aisettings.New(profile.Dir), keyringstore.New(profile.Dir), aiprovider.NewClient(nil))
	aiService.SetAccount(cloudSession)
	factory := appcontext.NewFactory(stores, clients, appcontext.Config{ProfileDir: profile.Dir}, appcontext.WithFolderSync(folderSyncService), appcontext.WithAgent(agentBridge), appcontext.WithBackups(backups.Backups{Service: backupService, Automatic: automaticBackup}), appcontext.WithAI(aiService))
	operations := usecases.NewUsecases(factory)
	localAPI.SetHandler(httpapi.NewRouter(localAPI, operations.Library))
	agentSocket.SetUsecases(operations.Agent)
	agentBridge.SetAttachments(cited)
	agentBridge.SetBacklinks(agentBacklinks(operations.Library.ListBacklinks))
	agentBridge.SetNoteSynchronizer(folderSyncService)
	agentBridge.SetFolderLinker(folderSyncService)
	home, _ := os.UserHomeDir()
	folderSyncService.Protect(home, profile.Dir, os.Getenv("XDG_CONFIG_HOME"), os.Getenv("XDG_DATA_HOME"))
	outliner := markdown.New()
	agentBridge.SetOutliner(func(body string) []core.Section {
		headings := outliner.Outline(body)
		sections := make([]core.Section, len(headings))
		for i, h := range headings {
			sections[i] = core.Section{ID: h.ID, Line: h.Line, Level: h.Level}
		}
		return sections
	})
	return &Context{
		Usecases:        operations,
		Shortcuts:       shortcutsService,
		LocalAPI:        localAPI,
		Repositories:    stores,
		Integrations:    clients,
		AutomaticBackup: automaticBackup,
		FolderSync:      folderSyncService,
		Agents:          agentBridge,
		AgentSocket:     agentSocket,
		syncObserver:    observer,
		cleanup:         cleaner,
	}
}

func (c *Context) SetSyncEditListener(fn func()) {
	c.syncObserver.SetListener(fn)
}

func (c *Context) Close() error {
	if c.cleanup != nil {
		c.cleanup.Close()
	}
	return c.Repositories.Library.Close()
}

func openLibrary(ctx context.Context, profileDir, notesPath string) libraryrepo.Repository {
	repository, err := libraryrepo.OpenRepository(ctx, profileDir, notesPath)
	if err != nil {
		return libraryrepo.BlockedAt(profileDir, notesPath, err)
	}
	if err := repository.Initialize(ctx, templates.StarterLibrary()); err != nil {
		_ = repository.Close()
		return libraryrepo.BlockedAt(profileDir, notesPath, err)
	}
	return repository
}

func agentBacklinks(usecase libraryusecases.ListBacklinksUsecase) bridge.BacklinkSource {
	return func(noteID string, notebookIDs []string) ([]bridge.BacklinkOutputData, error) {
		output, err := usecase.Execute(context.Background(), libraryusecases.ListBacklinksInput{NoteID: noteID, NotebookIDs: notebookIDs})
		if err != nil {
			return nil, err
		}
		backlinks := make([]bridge.BacklinkOutputData, 0, len(output.Data))
		for _, item := range output.Data {
			if item.NotebookID == nil {
				continue
			}
			lines := make([]bridge.BacklinkLineOutputData, len(item.Lines))
			for i, line := range item.Lines {
				lines[i] = bridge.BacklinkLineOutputData(line)
			}
			backlinks = append(backlinks, bridge.BacklinkOutputData{ID: item.NoteID, Title: item.Title, NotebookID: *item.NotebookID, Lines: lines})
		}
		return backlinks, nil
	}
}
