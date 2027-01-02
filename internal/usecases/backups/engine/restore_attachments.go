package engine

import (
	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

func (s *Service) readAttachments(raw []byte, lib *domain.Library) (map[string][]byte, error) {
	if s.attachments == nil {
		return nil, nil
	}
	cited := map[string]bool{}
	for _, id := range attachmentIDs(lib, s.attachments) {
		cited[id] = true
	}
	aliases, err := s.files.AttachmentAliases(raw)
	if err != nil {
		return nil, err
	}
	stored, err := s.files.Unbundle(raw)
	if err != nil {
		return nil, err
	}
	blobs := map[string][]byte{}
	for _, blob := range stored {
		if !allowedBackupBlob(blob.ID, cited, aliases) || blobs[blob.ID] != nil {
			return nil, apperrors.NewApplicationError(mappings.BackupReferenceError, nil)
		}
		if err := s.attachments.Verify(blob.ID, blob.Data); err != nil {
			return nil, err
		}
		blobs[blob.ID] = blob.Data
	}
	absent, err := s.files.MissingAttachments(raw)
	if err != nil {
		return nil, err
	}
	noted := map[string]bool{}
	for _, id := range absent {
		if !cited[id] || blobs[id] != nil || noted[id] {
			return nil, apperrors.NewApplicationError(mappings.BackupReferenceError, nil)
		}
		noted[id] = true
	}
	for id := range cited {
		if blobs[id] != nil || noted[id] {
			continue
		}
		target := aliases[id]
		if target != "" && blobs[target] != nil {
			continue
		}
		return nil, apperrors.NewApplicationError(mappings.BackupMissingAttachmentsError, nil)
	}
	return blobs, nil
}

func allowedBackupBlob(id string, cited map[string]bool, aliases map[string]string) bool {
	if cited[id] {
		return true
	}
	for source, stored := range aliases {
		if stored == id && cited[source] {
			return true
		}
	}
	return false
}
