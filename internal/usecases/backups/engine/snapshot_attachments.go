package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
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
	blobs, missing, err := s.collectBlobs(ctx, attachmentIDs(lib, s.attachments), len(raw))
	if err != nil || (len(blobs) == 0 && len(missing) == 0) {
		return raw, err
	}
	return s.files.Bundle(raw, blobs, missing)
}

func (s *Service) collectBlobs(ctx context.Context, ids []string, size int) ([]backupfiles.Blob, []string, error) {
	blobs := make([]backupfiles.Blob, 0, len(ids))
	missing := []string{}
	stored := map[string]bool{}
	for _, id := range ids {
		real, data, err := s.readCited(ctx, id)
		if errors.Is(err, os.ErrNotExist) {
			missing = append(missing, id)
			continue
		}
		if err != nil {
			return nil, nil, apperrors.NewApplicationError(mappings.BackupAttachmentReadError, fmt.Errorf("attachment %s: %w", id, err))
		}
		if err := s.attachments.Verify(real, data); err != nil {
			return nil, nil, err
		}
		if stored[real] {
			continue
		}
		stored[real] = true
		size += len(data)
		if size > Limit {
			return nil, nil, errSize
		}
		blobs = append(blobs, backupfiles.Blob{ID: real, Data: data})
	}
	return blobs, missing, nil
}

func (s *Service) readCited(ctx context.Context, id string) (string, []byte, error) {
	data, err := s.attachments.Read(id)
	if err == nil {
		return id, data, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", nil, err
	}
	aliases, ok := s.library.(interface {
		AttachmentAlias(context.Context, string) (string, bool, error)
	})
	if !ok {
		return "", nil, err
	}
	stored, found, aliasErr := aliases.AttachmentAlias(ctx, id)
	if aliasErr != nil {
		return "", nil, aliasErr
	}
	if !found {
		return "", nil, err
	}
	data, readErr := s.attachments.Read(stored)
	if errors.Is(readErr, os.ErrNotExist) {
		return "", nil, os.ErrNotExist
	}
	if readErr != nil {
		return "", nil, readErr
	}
	return stored, data, nil
}
