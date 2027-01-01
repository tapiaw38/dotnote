package domain

import "reflect"

func SyncNotebookEqual(a, b Notebook) bool { return reflect.DeepEqual(a, b) }

func SyncTemplateEqual(a, b Template) bool { return reflect.DeepEqual(a, b) }

func MergeSyncNotebook(base, local, remote *Notebook, _ string) SyncNotebookResult {
	equal := SyncNotebookEqual
	if base == nil {
		if local == nil {
			return syncNotebookResult(remote, nil, remote)
		}
		if remote == nil {
			return syncNotebookResult(local, nil, remote)
		}
		return syncNotebookResult(remote, nil, remote)
	}
	if local == nil || remote == nil {
		if local == nil && remote == nil {
			return SyncNotebookResult{}
		}
		if local == nil {
			if equal(*base, *remote) {
				return SyncNotebookResult{NeedsUpload: true}
			}
			return syncNotebookResult(remote, nil, remote)
		}
		if equal(*base, *local) {
			return SyncNotebookResult{}
		}
		return syncNotebookResult(local, nil, remote)
	}
	result := Notebook{
		ID:       remote.ID,
		Name:     syncPick(base.Name, local.Name, remote.Name),
		ParentID: cloneValue(syncPick(base.ParentID, local.ParentID, remote.ParentID)),
		Icon:     cloneValue(syncPick(base.Icon, local.Icon, remote.Icon)),
		Order:    cloneValue(syncPick(base.Order, local.Order, remote.Order)),
	}
	return syncNotebookResult(&result, nil, remote)
}

func syncNotebookResult(book, _ *Notebook, remote *Notebook) SyncNotebookResult {
	var result *Notebook
	if book != nil {
		value := book.Clone()
		result = &value
	}
	return SyncNotebookResult{Notebook: result, NeedsUpload: syncChanged(remote, result, SyncNotebookEqual)}
}

func MergeSyncTemplate(base, local, remote *Template, copyID string) SyncTemplateResult {
	equal := SyncTemplateEqual
	if base == nil {
		if local == nil {
			return syncTemplateResult(remote, nil, remote)
		}
		if remote == nil {
			return syncTemplateResult(local, nil, remote)
		}
		if equal(*local, *remote) {
			return syncTemplateResult(remote, nil, remote)
		}
		return syncTemplateConflict(local, remote, copyID)
	}
	if local == nil || remote == nil {
		if local == nil && remote == nil {
			return SyncTemplateResult{}
		}
		if local == nil {
			if equal(*base, *remote) {
				return SyncTemplateResult{NeedsUpload: true}
			}
			return syncTemplateResult(remote, nil, remote)
		}
		if equal(*base, *local) {
			return SyncTemplateResult{}
		}
		return syncTemplateResult(local, nil, remote)
	}
	if !equal(*base, *local) && !equal(*base, *remote) && !equal(*local, *remote) {
		return syncTemplateConflict(local, remote, copyID)
	}
	if equal(*base, *remote) {
		return syncTemplateResult(local, nil, remote)
	}
	return syncTemplateResult(remote, nil, remote)
}

func syncTemplateConflict(local, remote *Template, copyID string) SyncTemplateResult {
	copy := local.Clone()
	copy.ID = copyID
	copy.Title += " (conflicted copy)"
	return syncTemplateResult(remote, &copy, remote)
}

func syncTemplateResult(template, copy, remote *Template) SyncTemplateResult {
	var result *Template
	if template != nil {
		value := template.Clone()
		result = &value
	}
	return SyncTemplateResult{Template: result, Copy: copy, NeedsUpload: syncChanged(remote, result, SyncTemplateEqual)}
}
