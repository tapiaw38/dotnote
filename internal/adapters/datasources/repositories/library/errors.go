package library

import "errors"

var ErrNoteNotFound = errors.New("note not found")

type InvalidDataError struct{ Cause error }

func (e *InvalidDataError) Error() string { return e.Cause.Error() }

func (e *InvalidDataError) Unwrap() error { return e.Cause }
