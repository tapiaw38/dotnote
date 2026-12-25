package domain

import "errors"

var (
	ErrInvalidPreferences = errors.New("Invalid preferences")
	ErrInvalidFontFamily  = errors.New("Enter font names separated by commas.")
	ErrInvalidShortcuts   = errors.New("Use unique Ctrl shortcuts. Standard editing shortcuts are reserved.")
	ErrInvalidPageSize    = errors.New("Invalid PDF page size.")
	ErrVimMappingsTooLong = errors.New("Vim mappings are too long.")
	ErrInvalidWrapMode    = errors.New("Invalid line wrapping mode.")
)
