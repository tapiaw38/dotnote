package wailsadapter

import "dotnote/internal/usecases/library"

type (
	BulkRestoreRequest struct {
		Notes []RestoredNoteRequest `json:"notes"`
	}

	RestoredNoteRequest struct {
		NoteRequest
		Origin *NoteOriginRequest `json:"origin,omitempty"`
	}

	NoteOriginRequest struct {
		Client  string `json:"client"`
		Project string `json:"project"`
		Branch  string `json:"branch"`
		Commit  string `json:"commit"`
		At      int64  `json:"at"`
	}
)

func (r BulkRestoreRequest) fields() []library.NoteFields {
	notes := make([]library.NoteFields, 0, len(r.Notes))
	for _, request := range r.Notes {
		fields := request.NoteRequest.fields()
		if request.Origin != nil {
			origin := library.NoteOriginFields(*request.Origin)
			fields.Origin = &origin
		}
		notes = append(notes, fields)
	}
	return notes
}
