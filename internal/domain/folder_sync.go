package domain

import (
	"maps"
	"slices"
)

type FolderBinding struct {
	NotebookID string
	Folder     string
	Only       []string
	Files      map[string]FolderFileState
	Conflicts  int
	LastError  string
	State      string
	Branch     string
}

type FolderFileState struct {
	NoteID   string
	Hash     string
	Conflict bool
	Missing  bool
	Skip     bool
}

func (b FolderBinding) IsPaused() bool {
	return b.State == "paused"
}

func (b FolderBinding) Clone() FolderBinding {
	cloned := b
	cloned.Only = slices.Clone(b.Only)
	cloned.Files = maps.Clone(b.Files)
	return cloned
}
