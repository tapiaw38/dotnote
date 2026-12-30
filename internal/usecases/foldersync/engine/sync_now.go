package engine

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"

	"dotnote/internal/adapters/datasources/gitrepo"
	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

const missedBeforePause = 2

func (s *Service) SyncNow() error {
	s.mu.Lock()
	var errs []error
	imported := false
	before := s.states()
	for i := range s.bindings {
		changed, err := s.syncBinding(i)
		if s.bindings[i].State == StatePaused {
			delete(s.branches, s.bindings[i].NotebookID)
		} else {
			s.branches[s.bindings[i].NotebookID] = branchFor(s.bindings[i].Folder)
		}
		imported = imported || changed
		if err != nil {
			errs = append(errs, err)
		}
	}
	err := errors.Join(append(errs, s.writeConfig())...)
	listener, onState := s.onImport, s.onState
	changedState := !maps.Equal(before, s.states())
	s.mu.Unlock()
	if imported && listener != nil {
		listener()
	}
	if changedState && onState != nil {
		onState()
	}
	return err
}

func branchFor(folder string) string {
	info, ok := gitrepo.Read(folder)
	if !ok {
		return ""
	}
	if info.Branch != "" {
		return info.Branch
	}
	if len(info.Commit) > 7 {
		return strings.ToLower(info.Commit[:7])
	}
	return info.Commit
}

func (s *Service) writeConfig() error {
	if !s.dirty {
		return nil
	}
	if err := s.files.WriteConfig(s.bindings); err != nil {
		return err
	}
	s.dirty = false
	return nil
}

func (s *Service) syncBinding(index int) (bool, error) {
	previous := s.bindings[index]
	next := previous
	next.Files = maps.Clone(previous.Files)
	changed, err := s.syncOne(&next)
	switch {
	case err == nil:
		delete(s.missed, previous.NotebookID)
		next.LastError, next.State = "", StateActive
	default:
		next = previous
		next.LastError = apperrors.Wrap(mappings.FolderSyncUnexpectedError, err).Message()
		if s.files.Available(previous.Folder) {
			delete(s.missed, previous.NotebookID)
			next.State = StateError
		} else if s.missed[previous.NotebookID]++; s.missed[previous.NotebookID] >= missedBeforePause {
			next.State = StatePaused
		}
	}
	if next.State != previous.State || next.LastError != previous.LastError || next.Conflicts != previous.Conflicts || !maps.Equal(next.Files, previous.Files) {
		s.dirty = true
		s.bindings[index] = next
	}
	return changed, err
}

func (s *Service) syncOne(binding *Binding) (bool, error) {
	scan, err := s.scanner.ScanFolder(binding.Folder)
	if err != nil {
		return false, fmt.Errorf("Folder sync %q: %w", binding.Folder, err)
	}
	var changed bool
	err = libraryRepo.Apply(context.Background(), s.library, func(data *domain.Library) (bool, error) {
		if !data.HasNotebook(binding.NotebookID) {
			return false, apperrors.NewApplicationError(mappings.FolderSyncNotebookNotFoundError, nil)
		}
		var err error
		changed, err = s.reconcile(binding, data, scan, false)
		return changed, err
	})
	return changed && err == nil, err
}
