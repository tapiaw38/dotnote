package bootstrap

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"time"

	"dotnote/internal/adapters/datasources/agentproposals"
	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/platform/config"
	"dotnote/internal/platform/unixsocket"
)

type Session struct {
	Context       *Context
	Profile       config.Profile
	Lock          *os.File
	LockError     error
	RecoveryError error
}

func Open(profile config.Profile) Session {
	lock, lockErr := acquireAppLock(profile)
	if lockErr == nil {
		lockErr = profile.MigrateLegacy()
	}
	var recoveryErr error
	if lockErr == nil {
		_, recoveryErr = profile.SnapshotFirstUse()
	}
	session := Session{Profile: profile, Lock: lock, LockError: lockErr, RecoveryError: recoveryErr}
	if unavailable := errors.Join(lockErr, recoveryErr); unavailable != nil {
		session.Context = build(profile, libraryrepo.BlockedAt(profile.Dir, notesPath(profile), unavailable))
	} else {
		session.Context = New(profile)
		session.Context.Agents.SetProposalStore(agentproposals.New(profile.Dir))
		session.Context.cleanup.Start()
	}
	return session
}

func acquireAppLock(profile config.Profile) (*os.File, error) {
	deadline := time.Now().Add(3 * time.Second)
	for {
		lock, err := profile.TryAcquireLock()
		if !errors.Is(err, config.ErrProfileInUse) || appSocketResponds(profile) || time.Now().After(deadline) {
			return lock, err
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func appSocketResponds(profile config.Profile) bool {
	for _, name := range []string{"commands.sock", "capture.sock"} {
		connection, err := net.DialTimeout("unix", unixsocket.ProfilePath(profile.Dir, name), 50*time.Millisecond)
		if err == nil {
			_ = connection.Close()
			return true
		}
	}
	return false
}

func notesPath(profile config.Profile) string { return filepath.Join(profile.Dir, "notes.json") }

func New(profile config.Profile) *Context {
	return build(profile, openLibrary(context.Background(), profile.Dir, notesPath(profile)))
}
