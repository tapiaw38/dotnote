package domain

import (
	"reflect"
	"slices"
)

type SyncNoteResult struct {
	Note        *Note
	Copy        *Note
	NeedsUpload bool
}

type SyncNotebookResult struct {
	Notebook    *Notebook
	NeedsUpload bool
}

type SyncTemplateResult struct {
	Template    *Template
	Copy        *Template
	NeedsUpload bool
}

func syncPick[T any](base, local, remote T) T {
	if reflect.DeepEqual(local, base) || !reflect.DeepEqual(remote, base) {
		return remote
	}
	return local
}

func syncChanged[T any](base, value *T, equal func(T, T) bool) bool {
	if base == nil || value == nil {
		return base != nil || value != nil
	}
	return !equal(*base, *value)
}

func SyncNoteEqual(a, b Note) bool {
	a.UpdatedAt, b.UpdatedAt = 0, 0
	a.AgentUnread, b.AgentUnread = nil, nil
	a.Revisions, b.Revisions = nil, nil
	a.Tags = slices.Clone(a.Tags)
	b.Tags = slices.Clone(b.Tags)
	slices.Sort(a.Tags)
	slices.Sort(b.Tags)
	if len(a.Tags) == 0 {
		a.Tags = nil
	}
	if len(b.Tags) == 0 {
		b.Tags = nil
	}
	return reflect.DeepEqual(a, b)
}

func syncTags(base, local, remote []string) []string {
	if slices.Equal(base, local) {
		return slices.Clone(remote)
	}
	if slices.Equal(base, remote) {
		return slices.Clone(local)
	}
	baseSet, localSet, remoteSet := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, tag := range base {
		baseSet[tag] = true
	}
	for _, tag := range local {
		localSet[tag] = true
	}
	for _, tag := range remote {
		remoteSet[tag] = true
	}
	result := make([]string, 0, len(local)+len(remote))
	seen := map[string]bool{}
	for _, tag := range append(slices.Clone(remote), local...) {
		if !seen[tag] && syncPick(baseSet[tag], localSet[tag], remoteSet[tag]) {
			result = append(result, tag)
			seen[tag] = true
		}
	}
	return result
}

func syncCopyNote(local Note, id string, now float64) *Note {
	title := local.Title
	if title == "" {
		title = "Untitled note"
	}
	return &Note{ID: id, NotebookID: cloneValue(local.NotebookID), Title: title + " (conflicted copy)", Body: local.Body, Tags: slices.Clone(local.Tags), Status: local.Status, ConflictCopy: true, CreatedAt: cloneValue(&now), UpdatedAt: now}
}

func syncNoteResult(note *Note, copy *Note, remote *Note) SyncNoteResult {
	return SyncNoteResult{Note: note, Copy: copy, NeedsUpload: syncChanged(remote, note, SyncNoteEqual)}
}
