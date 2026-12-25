package engine

import (
	"context"
	"fmt"
	"sort"

	"dotnote/internal/adapters/datasources/backupfiles"
	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

func attachmentIDs(lib *domain.Library, store AttachmentFiles) []string {
	if store == nil {
		return nil
	}
	seen := map[string]bool{}
	add := func(body string) {
		for _, id := range store.ReferencedIDs(body) {
			seen[id] = true
		}
	}
	for _, note := range lib.Notes {
		add(note.Body)
		for _, rev := range note.Revisions {
			add(rev.Body)
		}
	}
	for _, template := range lib.Templates {
		add(template.Body)
	}
	ids := make([]string, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (s *Service) embedAttachments(ctx context.Context, raw []byte) ([]byte, error) {
	if len(raw) > Limit {
		return nil, errSize
	}
	if s.attachments == nil {
		return raw, nil
	}
	lib, err := s.library.SnapshotLibrary(ctx, raw)
	if err != nil {
		return nil, err
	}
	blobs, err := s.collectBlobs(attachmentIDs(lib, s.attachments), len(raw))
	if err != nil || len(blobs) == 0 {
		return raw, err
	}
	return s.files.Bundle(raw, blobs)
}

func (s *Service) collectBlobs(ids []string, size int) ([]backupfiles.Blob, error) {
	blobs := make([]backupfiles.Blob, 0, len(ids))
	for _, id := range ids {
		data, err := s.attachments.Read(id)
		if err != nil {
			return nil, apperrors.NewApplicationError(mappings.BackupAttachmentReadError, fmt.Errorf("attachment %s: %w", id, err))
		}
		if err := s.attachments.Verify(id, data); err != nil {
			return nil, err
		}
		size += len(data)
		if size > Limit {
			return nil, errSize
		}
		blobs = append(blobs, backupfiles.Blob{ID: id, Data: data})
	}
	return blobs, nil
}

func (s *Service) readAttachments(raw []byte, lib *domain.Library) (map[string][]byte, error) {
	if s.attachments == nil {
		return nil, nil
	}
	expected := map[string]bool{}
	for _, id := range attachmentIDs(lib, s.attachments) {
		expected[id] = true
	}
	stored, err := s.files.Unbundle(raw)
	if err != nil {
		return nil, err
	}
	blobs := map[string][]byte{}
	for _, blob := range stored {
		if !expected[blob.ID] || blobs[blob.ID] != nil {
			return nil, apperrors.NewApplicationError(mappings.BackupReferenceError, nil)
		}
		if err := s.attachments.Verify(blob.ID, blob.Data); err != nil {
			return nil, err
		}
		blobs[blob.ID] = blob.Data
	}
	if len(blobs) != len(expected) {
		return nil, apperrors.NewApplicationError(mappings.BackupMissingAttachmentsError, nil)
	}
	return blobs, nil
}
