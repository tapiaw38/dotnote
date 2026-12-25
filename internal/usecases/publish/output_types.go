package publish

import (
	"dotnote/internal/domain"
	"dotnote/internal/usecases/library"
)

type StateOutputData struct {
	Configured bool `json:"configured"`
}

func toNoteOutputData(note domain.Note) library.NoteOutputData {
	return library.ToNoteOutputData(note)
}
