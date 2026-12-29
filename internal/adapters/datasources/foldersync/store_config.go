package foldersync

import (
	"encoding/json"
	"os"
	"path/filepath"

	"dotnote/internal/domain"
	"dotnote/internal/platform/fsutil"
)

type (
	folderFileStateJSON struct {
		NoteID   string `json:"noteId"`
		Hash     string `json:"hash"`
		Conflict bool   `json:"conflict,omitempty"`
		Missing  bool   `json:"missing,omitempty"`
		Skip     bool   `json:"skip,omitempty"`
	}

	folderBindingJSON struct {
		NotebookID string                         `json:"notebookId"`
		Folder     string                         `json:"folder"`
		Only       []string                       `json:"only,omitempty"`
		Files      map[string]folderFileStateJSON `json:"files"`
		Conflicts  int                            `json:"conflicts"`
		LastError  string                         `json:"lastError,omitempty"`
		State      string                         `json:"state,omitempty"`
	}

	configJSON struct {
		Bindings []folderBindingJSON `json:"bindings"`
	}
)

func (s *Store) ReadConfig() ([]domain.FolderBinding, error) {
	b, err := os.ReadFile(filepath.Join(s.profile, "folder-sync.json"))
	if os.IsNotExist(err) {
		return []domain.FolderBinding{}, nil
	}
	if err != nil {
		return nil, err
	}
	var c configJSON
	if json.Unmarshal(b, &c) != nil || c.Bindings == nil {
		return []domain.FolderBinding{}, nil
	}
	out := make([]domain.FolderBinding, len(c.Bindings))
	for i, raw := range c.Bindings {
		var files map[string]domain.FolderFileState
		if raw.Files != nil {
			files = make(map[string]domain.FolderFileState, len(raw.Files))
			for rel, st := range raw.Files {
				files[rel] = domain.FolderFileState(st)
			}
		}
		out[i] = domain.FolderBinding{
			NotebookID: raw.NotebookID,
			Folder:     raw.Folder,
			Only:       raw.Only,
			Files:      files,
			Conflicts:  raw.Conflicts,
			LastError:  raw.LastError,
			State:      raw.State,
		}
	}
	return out, nil
}

func (s *Store) WriteConfig(bindings []domain.FolderBinding) error {
	if err := os.MkdirAll(s.profile, 0700); err != nil {
		return err
	}
	encoded := make([]folderBindingJSON, len(bindings))
	for i, binding := range bindings {
		var files map[string]folderFileStateJSON
		if binding.Files != nil {
			files = make(map[string]folderFileStateJSON, len(binding.Files))
			for rel, st := range binding.Files {
				files[rel] = folderFileStateJSON(st)
			}
		}
		encoded[i] = folderBindingJSON{
			NotebookID: binding.NotebookID,
			Folder:     binding.Folder,
			Only:       binding.Only,
			Files:      files,
			Conflicts:  binding.Conflicts,
			LastError:  binding.LastError,
			State:      binding.State,
		}
	}
	b, err := json.MarshalIndent(configJSON{Bindings: encoded}, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFile(filepath.Join(s.profile, "folder-sync.json"), append(b, '\n'))
}
