package cleanup

import (
	"context"
	"log/slog"
	"time"

	"dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
)

type Library interface {
	CleanAttachments(context.Context, func(*domain.Library, map[string]string, map[string]int64) (library.AttachmentCleanupChanges, error)) error
	PurgeTrash(context.Context, time.Time) error
}

type Attachments interface {
	WithCleanup(func(attachments.CleanupFiles) error) error
	ReferencedIDs(string) []string
}

type BackupLock interface {
	WithCleanupLock(func() error) (bool, error)
}

type PendingBodies interface {
	WithPendingBodies(func([]string) error) error
}

type Service struct {
	library Library
	files   Attachments
	backup  BackupLock
	pending PendingBodies
	now     func() time.Time
}

func New(library Library, files Attachments, backup BackupLock, pending PendingBodies, now func() time.Time) *Service {
	return &Service{library: library, files: files, backup: backup, pending: pending, now: now}
}

func (s *Service) CleanAttachments(ctx context.Context) error {
	_, err := s.backup.WithCleanupLock(func() error {
		run := func(bodies []string) error {
			return s.files.WithCleanup(func(files attachments.CleanupFiles) error {
				return s.library.CleanAttachments(ctx, func(lib *domain.Library, aliases map[string]string, orphans map[string]int64) (library.AttachmentCleanupChanges, error) {
					return s.decide(files, lib, aliases, orphans, bodies)
				})
			})
		}
		if s.pending == nil {
			return run(nil)
		}
		return s.pending.WithPendingBodies(run)
	})
	return err
}

func (s *Service) decide(files attachments.CleanupFiles, lib *domain.Library, aliases map[string]string, orphans map[string]int64, bodies []string) (library.AttachmentCleanupChanges, error) {
	changes := library.AttachmentCleanupChanges{SetOrphans: map[string]int64{}}
	list, err := files.List()
	if err != nil {
		return changes, err
	}
	used := s.referenced(lib, bodies)
	for source, stored := range aliases {
		if used[source] {
			used[stored] = true
		}
	}
	now := s.now()
	seen := make(map[string]bool, len(list))
	for _, file := range list {
		seen[file.ID] = true
		since, exists := orphans[file.ID]
		if used[file.ID] {
			if exists {
				changes.DeleteOrphans = append(changes.DeleteOrphans, file.ID)
			}
			continue
		}
		if !exists || since > now.UnixMilli() {
			changes.SetOrphans[file.ID] = now.UnixMilli()
			continue
		}
		if now.UnixMilli()-since <= int64((30*24*time.Hour)/time.Millisecond) || !file.Modified.Before(now.Add(-30*24*time.Hour)) {
			continue
		}
		if err := files.Remove(file.ID); err != nil {
			slog.Error("attachment cleanup could not remove file", "errorType", "remove")
			continue
		}
		changes.DeleteOrphans = append(changes.DeleteOrphans, file.ID)
		for source, stored := range aliases {
			if stored == file.ID && !used[source] {
				changes.DeleteAliases = append(changes.DeleteAliases, source)
			}
		}
	}
	for id := range orphans {
		if !seen[id] {
			changes.DeleteOrphans = append(changes.DeleteOrphans, id)
		}
	}
	return changes, nil
}

func (s *Service) referenced(lib *domain.Library, bodies []string) map[string]bool {
	used := map[string]bool{}
	add := func(body string) {
		for _, id := range s.files.ReferencedIDs(body) {
			used[id] = true
		}
	}
	for _, body := range bodies {
		add(body)
	}
	for _, note := range lib.Notes {
		add(note.Body)
		for _, revision := range note.Revisions {
			add(revision.Body)
		}
	}
	for _, template := range lib.Templates {
		add(template.Body)
	}
	return used
}
