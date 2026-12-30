package foldersync

import "dotnote/internal/usecases/foldersync/engine"

type (
	FileStateOutputData struct {
		NoteID   string `json:"noteId"`
		Hash     string `json:"hash"`
		Conflict bool   `json:"conflict,omitempty"`
		Missing  bool   `json:"missing,omitempty"`
		Skip     bool   `json:"skip,omitempty"`
	}

	BindingOutputData struct {
		NotebookID string                         `json:"notebookId"`
		Folder     string                         `json:"folder"`
		Only       []string                       `json:"only,omitempty"`
		Files      map[string]FileStateOutputData `json:"files"`
		Conflicts  int                            `json:"conflicts"`
		LastError  string                         `json:"lastError,omitempty"`
		State      string                         `json:"state,omitempty"`
		Branch     string                         `json:"branch,omitempty"`
	}

	LinkResultOutputData struct {
		NotebookID string   `json:"notebookId"`
		Created    []string `json:"created"`
		Imported   int      `json:"imported"`
		Conflicts  int      `json:"conflicts"`
	}

	RelinkPreviewOutputData struct {
		Previous   string   `json:"previous"`
		Folder     string   `json:"folder"`
		Known      int      `json:"known"`
		Matched    int      `json:"matched"`
		Created    int      `json:"created"`
		Updated    int      `json:"updated"`
		Edited     int      `json:"edited"`
		Imported   int      `json:"imported"`
		Conflicts  int      `json:"conflicts"`
		Subfolders []string `json:"subfolders"`
	}

	CandidateOutputData struct {
		Folder    string `json:"folder"`
		Matched   int    `json:"matched"`
		Identical int    `json:"identical"`
		Total     int    `json:"total"`
		Preferred bool   `json:"preferred"`
	}
)

func toBindingOutputData(binding engine.Binding) BindingOutputData {
	var files map[string]FileStateOutputData
	if binding.Files != nil {
		files = make(map[string]FileStateOutputData, len(binding.Files))
		for path, state := range binding.Files {
			files[path] = FileStateOutputData(state)
		}
	}
	return BindingOutputData{
		NotebookID: binding.NotebookID,
		Folder:     binding.Folder,
		Only:       binding.Only,
		Files:      files,
		Conflicts:  binding.Conflicts,
		LastError:  binding.LastError,
		State:      binding.State,
		Branch:     binding.Branch,
	}
}

func toBindingOutputDataList(bindings []engine.Binding) []BindingOutputData {
	data := make([]BindingOutputData, 0, len(bindings))
	for _, binding := range bindings {
		data = append(data, toBindingOutputData(binding))
	}
	return data
}

func ToLinkResultOutputData(result engine.LinkResult) LinkResultOutputData {
	return LinkResultOutputData(result)
}

func toCandidateOutputDataList(candidates []engine.Candidate) []CandidateOutputData {
	data := make([]CandidateOutputData, 0, len(candidates))
	for _, candidate := range candidates {
		data = append(data, CandidateOutputData(candidate))
	}
	return data
}
