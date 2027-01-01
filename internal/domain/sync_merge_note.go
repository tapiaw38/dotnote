package domain

import "reflect"

func MergeSyncNote(base, local, remote *Note, copyID string, now float64) SyncNoteResult {
	if base == nil {
		return syncJoinNote(local, remote, copyID, now)
	}
	if local == nil && remote == nil {
		return SyncNoteResult{}
	}
	if local == nil {
		if syncNoteEqualIgnoringTrash(*base, *remote) {
			return SyncNoteResult{NeedsUpload: true}
		}
		value := remote.Clone()
		return syncNoteResult(&value, nil, remote)
	}
	if remote == nil {
		if syncNoteEqualIgnoringTrash(*base, *local) {
			return SyncNoteResult{}
		}
		value := local.Clone()
		return syncNoteResult(&value, nil, remote)
	}
	result := local.Clone()
	conflict := false
	if local.Title != base.Title && remote.Title != base.Title && local.Title != remote.Title {
		conflict = true
	}
	body, bodyOK := MergeSyncText(base.Body, local.Body, remote.Body)
	conflict = conflict || !bodyOK || len(body) > MaxNoteBytes
	if conflict {
		result = remote.Clone()
	} else {
		result.Title = syncPick(base.Title, local.Title, remote.Title)
		result.Body = body
		result.NotebookID = cloneValue(syncPick(base.NotebookID, local.NotebookID, remote.NotebookID))
		result.Tags = syncTags(base.Tags, local.Tags, remote.Tags)
		result.Status = syncPick(base.Status, local.Status, remote.Status)
		result.Pinned = cloneValue(syncPick(base.Pinned, local.Pinned, remote.Pinned))
		result.SourceTemplateID = cloneValue(syncPick(base.SourceTemplateID, local.SourceTemplateID, remote.SourceTemplateID))
		result.CreatedAt = cloneValue(syncPick(base.CreatedAt, local.CreatedAt, remote.CreatedAt))
		result.DeletedAt = cloneValue(syncPick(base.DeletedAt, local.DeletedAt, remote.DeletedAt))
		result.Published = cloneValue(syncPick(base.Published, local.Published, remote.Published))
		result.Order = cloneValue(syncPick(base.Order, local.Order, remote.Order))
		result.ConflictCopy = syncPick(base.ConflictCopy, local.ConflictCopy, remote.ConflictCopy)
		result.Origin = cloneValue(syncPick(base.Origin, local.Origin, remote.Origin))
	}
	if syncTrashAgainstEdit(*base, *local, *remote) {
		result.DeletedAt = nil
	}
	result.UpdatedAt = max(local.UpdatedAt, remote.UpdatedAt)
	result.AgentUnread = cloneValue(local.AgentUnread)
	result.Revisions = append([]Revision(nil), local.Revisions...)
	if result.Title != local.Title || result.Body != local.Body {
		result.Remember(now)
		result.Revisions[0] = Revision{Title: local.Title, Body: local.Body, UpdatedAt: local.UpdatedAt, SavedAt: now}
	}
	var copy *Note
	if conflict {
		copy = syncCopyNote(*local, copyID, now)
	}
	return syncNoteResult(&result, copy, remote)
}

func syncJoinNote(local, remote *Note, copyID string, now float64) SyncNoteResult {
	if local == nil {
		if remote == nil {
			return SyncNoteResult{}
		}
		value := remote.Clone()
		return syncNoteResult(&value, nil, remote)
	}
	if remote == nil {
		value := local.Clone()
		return syncNoteResult(&value, nil, remote)
	}
	value := remote.Clone()
	value.UpdatedAt = max(local.UpdatedAt, remote.UpdatedAt)
	value.AgentUnread = cloneValue(local.AgentUnread)
	value.Revisions = append([]Revision(nil), local.Revisions...)
	var copy *Note
	if local.Title != remote.Title || local.Body != remote.Body {
		copy = syncCopyNote(*local, copyID, now)
	} else {
		value.Tags = syncTags(nil, local.Tags, remote.Tags)
	}
	if local.Title != value.Title || local.Body != value.Body {
		value.Remember(now)
		value.Revisions[0] = Revision{Title: local.Title, Body: local.Body, UpdatedAt: local.UpdatedAt, SavedAt: now}
	}
	return syncNoteResult(&value, copy, remote)
}

func syncTrashAgainstEdit(base, local, remote Note) bool {
	if local.DeletedAt != nil && remote.DeletedAt != nil {
		return false
	}
	localTrashed := !reflect.DeepEqual(local.DeletedAt, base.DeletedAt) && local.DeletedAt != nil
	remoteTrashed := !reflect.DeepEqual(remote.DeletedAt, base.DeletedAt) && remote.DeletedAt != nil
	local.DeletedAt, remote.DeletedAt = base.DeletedAt, base.DeletedAt
	return (localTrashed && remote.DeletedAt == nil && !SyncNoteEqual(base, remote)) || (remoteTrashed && local.DeletedAt == nil && !SyncNoteEqual(base, local))
}

func syncNoteEqualIgnoringTrash(a, b Note) bool {
	if b.DeletedAt != nil {
		b.DeletedAt = a.DeletedAt
	}
	return SyncNoteEqual(a, b)
}
