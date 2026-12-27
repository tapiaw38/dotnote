package bridge

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/foldersync/engine"

	"github.com/google/uuid"
)

const notebookProposal = "notebook"

func notebookArguments(input map[string]any) (string, string, error) {
	parent, _ := input["parentNotebookId"].(string)
	name, _ := input["name"].(string)
	name = strings.TrimSpace(name)
	if parent == "" {
		return "", "", apperrors.NewApplicationError(mappings.AgentScopeNotFoundError, nil)
	}
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 80 || strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".") || strings.ContainsAny(name, `<>:"/\|?*`) || strings.ContainsFunc(name, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == '\u2028' || r == '\u2029'
	}) {
		return "", "", apperrors.NewApplicationError(mappings.AgentNotebookNameInvalidError, nil)
	}
	return parent, name, nil
}

func (s *Service) checkNotebookLocked(lib *domain.Library, parent, name string) error {
	if !s.scope[parent] || !lib.HasNotebook(parent) {
		return apperrors.NewApplicationError(mappings.AgentScopeNotFoundError, nil)
	}
	for _, book := range lib.Notebooks {
		if book.ParentID == nil || *book.ParentID != parent || !strings.EqualFold(engine.NotebookFolderName(strings.TrimSpace(book.Name)), engine.NotebookFolderName(name)) {
			continue
		}
		err := apperrors.NewApplicationError(mappings.AgentNotebookNameConflictError, nil)
		if s.scope[book.ID] {
			return err.WithMessage(fmt.Sprintf("%s Existing shared notebook ID: %q.", err.Message(), book.ID))
		}
		return err
	}
	if len(s.scope) >= maxBooks {
		return apperrors.NewApplicationError(mappings.AgentShareLimitConflictError, nil)
	}
	return nil
}

func (s *Service) createNotebookLocked(parent, name string) (domain.Notebook, error) {
	book := domain.Notebook{ID: uuid.NewString(), Name: name, ParentID: &parent}
	var undo func()
	err := s.library.Update(func(current *domain.Library) error {
		if err := s.checkNotebookLocked(current, parent, name); err != nil {
			return err
		}
		var err error
		undo, err = s.grantLocked([]string{book.ID})
		if err != nil {
			return err
		}
		if err := current.AddNotebook(book); err != nil {
			return apperrors.NewApplicationError(mappings.AgentNotebookSaveInternalError, err)
		}
		return nil
	})
	if err != nil {
		if undo != nil {
			undo()
		}
		return domain.Notebook{}, err
	}
	return book, nil
}

func (s *Service) approveNotebookLocked(p *Proposal) (engine.LinkResult, error) {
	if !s.writes || !s.scope[p.NotebookID] {
		s.closeLocked(p, outcome{status: "failed", message: "The notebook could not be created because agent access changed."}, "failed")
		return engine.LinkResult{}, apperrors.NewApplicationError(mappings.AgentAccessChangedConflictError, nil)
	}
	book, err := s.createNotebookLocked(p.NotebookID, p.Title)
	if err != nil {
		s.closeLocked(p, outcome{status: "failed", message: "The notebook could not be created. The user saw why in Dotnote; nothing was changed."}, "failed")
		return engine.LinkResult{}, err
	}
	s.closeLocked(p, outcome{status: "approved", notebookID: book.ID}, "accepted")
	return engine.LinkResult{NotebookID: book.ID, Created: []string{book.ID}}, nil
}

func notebookLinked(lib *domain.Library, notebookID string, bound []string) bool {
	linked := make(map[string]bool, len(bound))
	for _, id := range bound {
		linked[id] = true
	}
	seen := map[string]bool{}
	for id := notebookID; id != "" && !seen[id]; {
		if linked[id] {
			return true
		}
		seen[id] = true
		book := lib.NotebookByID(id)
		if book == nil || book.ParentID == nil {
			break
		}
		id = *book.ParentID
	}
	return false
}

func (s *Service) reviewNotebook(p Proposal) (Proposal, error) {
	linker := s.folderLinker()
	if linker == nil {
		return p, nil
	}
	bound := linker.LinkedNotebooks()
	lib, err := s.library.Load()
	if err != nil {
		return Proposal{}, err
	}
	p.Linked = notebookLinked(lib, p.NotebookID, bound)
	return p, nil
}
