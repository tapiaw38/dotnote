package domain

type CodeFolders map[string]string

func (folders CodeFolders) ForNotebook(library *Library, notebookID string, linked []FolderBinding) string {
	for current := library.NotebookByID(notebookID); current != nil; current = parentNotebook(library, current) {
		for _, binding := range linked {
			if binding.NotebookID == current.ID && !binding.IsPaused() {
				return binding.Folder
			}
		}
	}
	for current := library.NotebookByID(notebookID); current != nil; current = parentNotebook(library, current) {
		if folder := folders[current.ID]; folder != "" {
			return folder
		}
	}
	return ""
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
