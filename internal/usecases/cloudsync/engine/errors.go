package engine

import (
	"context"
	"errors"
)

var (
	ErrTemporary       = errors.New("cloud sync temporarily unavailable")
	ErrSession         = errors.New("cloud sync requires a session")
	ErrPlan            = errors.New("cloud sync plan unavailable")
	ErrFreeEnded       = errors.New("cloud sync free month ended")
	ErrQuota           = errors.New("cloud sync quota exceeded")
	ErrLibraryMismatch = errors.New("cloud library mismatch")
	ErrLibraryMissing  = errors.New("cloud library not found")
	ErrObjectMissing   = errors.New("cloud object not found")
	ErrLibraryExists   = errors.New("cloud library already exists")
	ErrObjectInvalid   = errors.New("cloud sync object invalid")
	ErrKeyring         = errors.New("cloud sync keyring unavailable")
	ErrKey             = errors.New("cloud sync key rejected")
	ErrFormat          = errors.New("cloud sync format unsupported")
	ErrContent         = errors.New("cloud sync content rejected")
	ErrLibraryChanged  = errors.New("cloud library changed")
	ErrAccountChanged  = errors.New("cloud sync account changed")
	ErrUnavailable     = errors.New("cloud sync feature unavailable")
)

type halt struct {
	reason    string
	temporary bool
}

func (h halt) Error() string { return h.reason }

func pause(reason string) error { return halt{reason: reason} }

func temporary() error { return halt{reason: "temporary", temporary: true} }

func classify(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	var stopped halt
	if errors.As(err, &stopped) {
		return err
	}
	switch {
	case errors.Is(err, ErrSession):
		return pause("session")
	case errors.Is(err, ErrPlan):
		return pause("plan")
	case errors.Is(err, ErrFreeEnded):
		return pause("free_ended")
	case errors.Is(err, ErrQuota):
		return pause("quota")
	case errors.Is(err, ErrKey), errors.Is(err, ErrKeyring):
		if errors.Is(err, ErrKeyring) {
			return pause("keyring")
		}
		return pause("key")
	case errors.Is(err, ErrFormat):
		return pause("format")
	case errors.Is(err, ErrLibraryMissing):
		return pause("library_missing")
	case errors.Is(err, ErrLibraryMismatch), errors.Is(err, ErrLibraryChanged):
		return pause("library_changed")
	case errors.Is(err, ErrAccountChanged):
		return pause("account_changed")
	case errors.Is(err, ErrContent):
		return pause("content")
	case errors.Is(err, ErrTemporary), errors.Is(err, ErrObjectMissing), errors.Is(err, ErrObjectInvalid):
		return temporary()
	default:
		return temporary()
	}
}
