package domain

func (l *Library) RepairSyncReferences() {
	books := make(map[string]*Notebook, len(l.Notebooks))
	for i := range l.Notebooks {
		books[l.Notebooks[i].ID] = &l.Notebooks[i]
	}
	for i := range l.Notes {
		note := &l.Notes[i]
		if note.NotebookID != nil && books[*note.NotebookID] == nil {
			note.NotebookID = nil
		}
	}
	cycles := make(map[string]bool)
	visited := make(map[string]bool)
	for id := range books {
		path := make([]string, 0)
		indices := make(map[string]int)
		current := id
		for current != "" && !visited[current] {
			book := books[current]
			if book == nil {
				break
			}
			if index, ok := indices[current]; ok {
				for _, cycleID := range path[index:] {
					cycles[cycleID] = true
				}
				break
			}
			indices[current] = len(path)
			path = append(path, current)
			if book.ParentID == nil {
				break
			}
			if books[*book.ParentID] == nil {
				book.ParentID = nil
				break
			}
			current = *book.ParentID
		}
		for _, seen := range path {
			visited[seen] = true
		}
	}
	for id := range cycles {
		books[id].ParentID = nil
	}
}
