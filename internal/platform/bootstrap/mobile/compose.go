package mobile

import (
	"os"
	"time"

	"dotnote/internal/adapters/datasources/aisettings"
	attachmentsRepo "dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/datasources/backupfiles"
	"dotnote/internal/adapters/datasources/cloudsettings"
	"dotnote/internal/adapters/datasources/profilefiles"
	"dotnote/internal/adapters/datasources/repositories"
	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/adapters/integrations/aiprovider"
	"dotnote/internal/adapters/integrations/authapi"
	"dotnote/internal/adapters/integrations/cloudaccount"
	"dotnote/internal/adapters/integrations/coreapi"
	"dotnote/internal/adapters/integrations/indexstatus"
	keyringstore "dotnote/internal/adapters/integrations/keyring"
	"dotnote/internal/adapters/integrations/synccloud"
	"dotnote/internal/adapters/integrations/webpage"
	"dotnote/internal/adapters/markdown"
	wailsadapter "dotnote/internal/adapters/wails"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/platform/bootstrap/syncwiring"
	"dotnote/internal/platform/config"
	"dotnote/internal/usecases/account"
	"dotnote/internal/usecases/aiassistant"
	aiengine "dotnote/internal/usecases/aiassistant/engine"
	"dotnote/internal/usecases/attachments"
	backups "dotnote/internal/usecases/backups/engine"
	"dotnote/internal/usecases/cleanup"
	"dotnote/internal/usecases/cloudsync"
	"dotnote/internal/usecases/cloudsync/engine"
	"dotnote/internal/usecases/library"
	markdownusecases "dotnote/internal/usecases/markdown"
	"dotnote/internal/usecases/profiledata"
	webpageusecases "dotnote/internal/usecases/webpage"
)

func compose(profile config.Profile, lock *os.File, events Events, now func() time.Time) (*Session, error) {
	libraryRepo, err := openLibrary(profile)
	if err != nil {
		return nil, err
	}
	observed := syncwiring.New(libraryRepo)
	files := attachmentsRepo.New(profile.Dir)
	stores := &repositories.Repositories{
		Library:     observed,
		Attachments: files,
		Profile:     profilefiles.New(profile.Dir),
		Templates:   templates.NewRepository(),
		Cloud:       cloudsettings.New(profile.Dir),
	}
	clients := &integrations.Integrations{
		IndexStatus: indexstatus.NewMonitor(),
		Web:         webpage.NewClient(webpage.Options{}),
		Renderer:    markdown.New(),
	}
	endpoints, _ := stores.Cloud.Load()
	cloudSession := cloudaccount.New(authapi.NewClient(nil), coreapi.NewClient(nil), keyringstore.NewNamed("dotnote-cloud", profile.Dir), endpoints)
	clients.CloudAccount = cloudSession
	clients.CloudStore = synccloud.NewHTTPClient(cloudSession, nil)
	aiService := aiengine.New(aisettings.New(profile.Dir), keyringstore.New(profile.Dir), aiprovider.NewClient(nil))
	aiService.SetAccount(cloudSession)
	backupService := backups.New(observed, backupfiles.New(), files)
	automatic := backups.NewAutomatic(profile.Dir, backupService, backupfiles.New(), 650*time.Millisecond)
	factory := appcontext.NewFactory(stores, clients, appcontext.Config{ProfileDir: profile.Dir}, appcontext.WithAI(aiService), appcontext.WithBackups(backups.Backups{Service: backupService, Automatic: automatic}))
	opened := wire(profile, lock, events, observed, files, factory, cloudSession, clients, libraryRepo, automatic)
	opened.cleanup = cleanup.NewScheduler(cleanup.New(observed, files, backupService, nil, now), cleanup.ScanInterval)
	observed.SetCleanupListener(opened.cleanup.Changed)
	opened.cleanup.Start()
	return opened, nil
}

func wire(profile config.Profile, lock *os.File, events Events, observed *syncwiring.Observer, files attachmentsRepo.Repository, factory appcontext.Factory, cloudSession cloudaccount.Session, clients *integrations.Integrations, libraryRepo interface{ Notice() string }, automatic *backups.Automatic) *Session {
	accountAPI := wailsadapter.NewAccountAPI(account.NewUsecases(factory))
	identity := syncwiring.NewSession(cloudSession)
	syncService := cloudsync.NewService(observed, engine.AdaptClient(clients.CloudStore), syncwiring.NewSecrets(profile.Dir, identity), identity, engine.RealClock{}, files, func() {
		emit(events, "library:changed")
	}, func(status engine.Status) {
		emit(events, "sync:status", cloudsync.StatusOutputData{CompressImages: status.CompressImages, Phase: status.Phase, Reason: status.Reason, LastSyncedAt: status.LastSyncedAt, Pending: status.Pending, Conflicts: status.Conflicts, Skipped: status.Skipped})
	})
	wailsadapter.SetAccountSessionListener(accountAPI, syncService.NotifySession)
	observed.SetListener(syncService.NotifyEdit)
	clients.IndexStatus.SetListener(func(message string) { emit(events, "index:disabled", message) })
	profileAPI := profiledata.NewUsecases(factory)
	opened := &Session{
		Profile:     profile.Dir,
		App:         wailsadapter.New(profile.Dir),
		Library:     wailsadapter.NewLibraryAPI(library.NewUsecases(factory)),
		Settings:    wailsadapter.NewSettingsAPI(profileAPI),
		UIState:     wailsadapter.NewUIStateAPI(profileAPI),
		Markdown:    wailsadapter.NewMarkdownAPI(markdownusecases.NewUsecases(factory)),
		Attachments: wailsadapter.NewAttachmentAPI(attachments.NewUsecases(factory)),
		AI:          wailsadapter.NewAIAPI(aiassistant.NewUsecases(factory)),
		Account:     accountAPI,
		CloudSync:   wailsadapter.NewCloudSyncAPI(cloudsync.NewUsecases(syncService)),
		WebPage:     wailsadapter.NewWebPageAPI(webpageusecases.NewUsecases(factory)),
		media:       files,
		library:     observed,
		sync:        syncService,
		backup:      automatic,
		lock:        lock,
	}
	syncService.Start()
	if notice := libraryRepo.Notice(); notice != "" {
		emit(events, "index:disabled", notice)
	}
	return opened
}
