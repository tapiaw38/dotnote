package engine

//go:generate mockgen -source=engine.go -destination=mocks/engine_mock.go -package=mocks

type Engine interface {
	Status() []Binding
	Enable(folder, notebookID string, only []string) ([]Binding, error)
	Disable(notebookID string) ([]Binding, error)
	CheckRelink(RelinkRequest) (RelinkPreview, error)
	Relink(RelinkRequest, LinkCommit) (LinkResult, error)
	Suggest(notebookID string) ([]Candidate, error)
	RecreateFile(notebookID, noteID string) ([]Binding, error)
	SkipNote(notebookID, noteID string) ([]Binding, error)
	SyncNow() error
	NoteImages(noteID string) func(dest string, probe bool) (Image, error)
}
