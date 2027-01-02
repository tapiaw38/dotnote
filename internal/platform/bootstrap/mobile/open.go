package mobile

import (
	"context"
	"errors"
	"path/filepath"
	"time"

	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/datasources/templates"
	keyringstore "dotnote/internal/adapters/integrations/keyring"
	"dotnote/internal/platform/config"

	_ "time/tzdata"
)

func Open(profileDir, timezone string, secrets Secrets, events Events) (*Session, error) {
	return OpenWithClock(profileDir, timezone, secrets, events, time.Now)
}

func OpenWithClock(profileDir, timezone string, secrets Secrets, events Events, now func() time.Time) (*Session, error) {
	if profileDir == "" {
		return nil, errors.New("profile directory is required")
	}
	if secrets == nil {
		return nil, errors.New("secret store is required")
	}
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return nil, errors.New("time zone could not be loaded")
	}
	if time.Local.String() != location.String() {
		time.Local = location
	}
	profile := config.Profile{Dir: profileDir}
	lock, err := profile.TryAcquireLock()
	if err != nil {
		return nil, errors.New("profile lock could not be acquired")
	}
	if err := prepareTemp(filepath.Join(filepath.Dir(profileDir), "tmp")); err != nil {
		_ = lock.Close()
		return nil, errors.New("temporary directory could not be prepared")
	}
	keyringstore.UseHost(secrets)
	prepareNetwork()
	session, err := compose(profile, lock, events, now)
	if err != nil {
		keyringstore.UseHost(nil)
		_ = lock.Close()
		return nil, errors.New("library could not be opened")
	}
	return session, nil
}

func openLibrary(profile config.Profile) (libraryrepo.Repository, error) {
	repository, err := libraryrepo.OpenRepository(context.Background(), profile.Dir, filepath.Join(profile.Dir, "notes.json"))
	if err != nil {
		return nil, err
	}
	if err := repository.Initialize(context.Background(), templates.StarterLibrary()); err != nil {
		_ = repository.Close()
		return nil, err
	}
	return repository, nil
}

func emit(events Events, name string, args ...any) {
	if events == nil {
		return
	}
	events.Emit(name, encodeEvent(args...))
}
