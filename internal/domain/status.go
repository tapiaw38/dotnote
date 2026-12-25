package domain

type NoteStatus string

const (
	NoteStatusActive    NoteStatus = "Active"
	NoteStatusOnHold    NoteStatus = "On hold"
	NoteStatusCompleted NoteStatus = "Completed"
	NoteStatusDropped   NoteStatus = "Dropped"
)

func (s NoteStatus) Valid() bool {
	switch s {
	case NoteStatusActive, NoteStatusOnHold, NoteStatusCompleted, NoteStatusDropped:
		return true
	}
	return false
}
