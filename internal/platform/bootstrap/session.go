package bootstrap

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"dotnote/internal/adapters/datasources/agentproposals"
	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/platform/config"
)

type Session struct {
	Context       *Context
	Profile       config.Profile
	Lock          *os.File
	LockError     error
	RecoveryError error
}

func Open(profile config.Profile) Session {
	lock, lockErr := profile.TryAcquireLock()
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
	}
	return session
}

func notesPath(profile config.Profile) string { return filepath.Join(profile.Dir, "notes.json") }

func New(profile config.Profile) *Context {
	return build(profile, openLibrary(context.Background(), profile.Dir, notesPath(profile)))
}
