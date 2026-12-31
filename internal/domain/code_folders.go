package domain

type CodeFolders map[string]string

type CodeFolderSelection struct {
	Path       string
	Linked     bool
	NotebookID string
}

func (folders CodeFolders) SelectForNotebook(library *Library, notebookID string, linked []FolderBinding) CodeFolderSelection {
	for current := library.NotebookByID(notebookID); current != nil; current = parentNotebook(library, current) {
		for _, binding := range linked {
			if binding.NotebookID == current.ID && !binding.IsPaused() {
				return CodeFolderSelection{Path: binding.Folder, Linked: true, NotebookID: current.ID}
			}
		}
	}
	for current := library.NotebookByID(notebookID); current != nil; current = parentNotebook(library, current) {
		if folder := folders[current.ID]; folder != "" {
			return CodeFolderSelection{Path: folder, NotebookID: current.ID}
		}
	}
	return CodeFolderSelection{}
}

func (folders CodeFolders) ForNotebook(library *Library, notebookID string, linked []FolderBinding) string {
	return folders.SelectForNotebook(library, notebookID, linked).Path
}

func (folders CodeFolders) Set(notebookID, folder string) {
	if folder == "" {
		delete(folders, notebookID)
		return
	}
	folders[notebookID] = folder
}

func parentNotebook(library *Library, notebook *Notebook) *Notebook {
	if notebook.ParentID == nil {
		return nil
	}
	return library.NotebookByID(*notebook.ParentID)
}
