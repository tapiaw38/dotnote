package bridge

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type notebookSettings struct {
	value Settings
	fail  bool
}

func (s *notebookSettings) Load() (Settings, error) { return s.value, nil }
func (s *notebookSettings) Save(value Settings) error {
	if s.fail {
		return errors.New("settings write failed")
	}
	s.value = value
	return nil
}

type notebookLibrary struct {
	data       *domain.Library
	failCommit bool
}

func (l *notebookLibrary) Load() (*domain.Library, error) { return l.data.Clone(), nil }
func (l *notebookLibrary) Update(change func(*domain.Library) error) error {
	next := l.data.Clone()
	if err := change(next); err != nil {
		return err
	}
	if l.failCommit {
		return errors.New("library write failed")
	}
	l.data = next
	return nil
}

func notebookFixture(t *testing.T) (*Service, *notebookLibrary, *notebookSettings, string) {
	t.Helper()
	parent := "shared"
	lib := &notebookLibrary{data: &domain.Library{Notebooks: []domain.Notebook{
		{ID: parent, Name: "Work"},
		{ID: "other", Name: "Other"},
		{ID: "private-child", Name: "Private", ParentID: &parent},
	}}}
	settings := &notebookSettings{}
	svc := New(lib, settings, "")
	restore := true
	_, err := svc.Configure(true, []string{parent, "other"}, true, &restore, true)
	require.NoError(t, err)
	session := svc.NewSession()
	_, err = svc.Dispatch(session, "hello", map[string]any{"name": "agent"})
	require.NoError(t, err)
	return svc, lib, settings, session
}

func TestNotebookProposalAndDirectCreation(t *testing.T) {
	for _, direct := range []bool{false, true} {
		t.Run(fmt.Sprint("direct=", direct), func(t *testing.T) {
			svc, lib, settings, session := notebookFixture(t)
			announced := 0
			svc.SetLibraryListener(func() { announced++; svc.Get() })
			request := map[string]any{"parentNotebookId": "shared", "name": "  API  "}
			var id string
			if direct {
				result, err := svc.Dispatch(session, "create_notebook", request)
				require.NoError(t, err)
				id = result.(map[string]any)["notebookId"].(string)
			} else {
				result, err := svc.Dispatch(session, "propose_create_notebook", request)
				require.NoError(t, err)
				proposalID := result.(map[string]any)["proposalId"].(string)
				require.Len(t, lib.data.Notebooks, 3)
				proposal, err := svc.Review(proposalID)
				require.NoError(t, err)
				assert.Equal(t, notebookProposal, proposal.Kind)
				assert.Equal(t, "API", proposal.Title)
				assert.False(t, proposal.Linked)
				approved, err := svc.Approve(proposalID)
				require.NoError(t, err)
				id = approved.NotebookID
				status, err := svc.Dispatch(session, "proposal_status", map[string]any{"proposalId": proposalID})
				require.NoError(t, err)
				assert.Equal(t, "approved", status.(map[string]any)["status"])
				assert.Equal(t, id, status.(map[string]any)["notebookId"])
			}
			book := lib.data.NotebookByID(id)
			require.NotNil(t, book)
			assert.Equal(t, "API", book.Name)
			require.NotNil(t, book.ParentID)
			assert.Equal(t, "shared", *book.ParentID)
			assert.ElementsMatch(t, []string{"shared", "other", id}, svc.Get().Books)
			assert.ElementsMatch(t, []string{"shared", "other", id}, settings.value.Books)
			assert.Equal(t, 1, announced)
		})
	}
}

func TestNotebookRequestsValidateScopeNamesAndPermissions(t *testing.T) {
	cases := map[string]struct {
		parent, name, message string
	}{
		"root":          {"", "New", "permitted scope"},
		"private":       {"private-child", "New", "permitted scope"},
		"missing":       {"absent", "New", "permitted scope"},
		"empty":         {"shared", "  ", "valid notebook name"},
		"path":          {"shared", "a/b", "valid notebook name"},
		"hidden":        {"shared", ".hidden", "valid notebook name"},
		"control":       {"shared", "A\nB", "valid notebook name"},
		"too long":      {"shared", strings.Repeat("a", 81), "valid notebook name"},
		"private match": {"shared", "private", "already exists"},
	}
	for name, tc := range cases {
		for _, tool := range []string{"create_notebook", "propose_create_notebook"} {
			t.Run(name+"/"+tool, func(t *testing.T) {
				svc, lib, _, session := notebookFixture(t)
				before := lib.data.Clone()
				_, err := svc.Dispatch(session, tool, map[string]any{"parentNotebookId": tc.parent, "name": tc.name})
				require.ErrorContains(t, err, tc.message)
				assert.NotContains(t, err.Error(), "private-child")
				assert.Equal(t, before, lib.data)
				assert.Empty(t, svc.Get().Pending)
			})
		}
	}
	t.Run("folder-safe names cannot collide with a private sibling", func(t *testing.T) {
		svc, lib, _, session := notebookFixture(t)
		parent := "shared"
		lib.data.Notebooks = append(lib.data.Notebooks, domain.Notebook{ID: "another-private", Name: "Specs?", ParentID: &parent})
		_, err := svc.Dispatch(session, "propose_create_notebook", map[string]any{"parentNotebookId": parent, "name": "Specs-"})
		require.ErrorContains(t, err, "already exists")
		assert.NotContains(t, err.Error(), "another-private")
	})
	t.Run("shared match gives its id", func(t *testing.T) {
		svc, lib, _, session := notebookFixture(t)
		parent := "shared"
		lib.data.Notebooks = append(lib.data.Notebooks, domain.Notebook{ID: "visible-child", Name: "API", ParentID: &parent})
		restore := true
		_, err := svc.Configure(true, []string{"shared", "other", "visible-child"}, true, &restore, true)
		require.NoError(t, err)
		_, err = svc.Dispatch(session, "create_notebook", map[string]any{"parentNotebookId": parent, "name": "api"})
		require.ErrorContains(t, err, "visible-child")
	})
	t.Run("direct write disabled", func(t *testing.T) {
		svc, lib, _, session := notebookFixture(t)
		_, err := svc.Configure(true, []string{"shared"}, true, nil, false)
		require.NoError(t, err)
		_, err = svc.Dispatch(session, "create_notebook", map[string]any{"parentNotebookId": "shared", "name": "new"})
		require.ErrorContains(t, err, "Direct write is disabled")
		assert.Len(t, lib.data.Notebooks, 3)
	})
	t.Run("proposals disabled", func(t *testing.T) {
		svc, lib, _, session := notebookFixture(t)
		_, err := svc.Configure(true, []string{"shared"}, false, nil, true)
		require.NoError(t, err)
		for _, tool := range []string{"create_notebook", "propose_create_notebook"} {
			_, err = svc.Dispatch(session, tool, map[string]any{"parentNotebookId": "shared", "name": "new"})
			require.Error(t, err)
		}
		assert.Len(t, lib.data.Notebooks, 3)
	})
}

func TestNotebookApprovalRevalidatesAndRecordsFailure(t *testing.T) {
	for name, change := range map[string]func(*Service, *notebookLibrary, *notebookSettings){
		"scope revoked": func(s *Service, _ *notebookLibrary, _ *notebookSettings) {
			_, err := s.Configure(true, []string{"other"}, true, nil, true)
			if err != nil {
				panic(err)
			}
		},
		"proposals revoked": func(s *Service, _ *notebookLibrary, _ *notebookSettings) {
			_, err := s.Configure(true, []string{"shared"}, false, nil, true)
			if err != nil {
				panic(err)
			}
		},
		"parent removed": func(_ *Service, l *notebookLibrary, _ *notebookSettings) {
			l.data.Notebooks = l.data.Notebooks[1:]
		},
		"name taken": func(_ *Service, l *notebookLibrary, _ *notebookSettings) {
			parent := "shared"
			l.data.Notebooks = append(l.data.Notebooks, domain.Notebook{ID: "new-private", Name: "API", ParentID: &parent})
		},
		"settings save fails":  func(_ *Service, _ *notebookLibrary, s *notebookSettings) { s.fail = true },
		"library commit fails": func(_ *Service, l *notebookLibrary, _ *notebookSettings) { l.failCommit = true },
	} {
		t.Run(name, func(t *testing.T) {
			svc, lib, settings, session := notebookFixture(t)
			queued, err := svc.Dispatch(session, "propose_create_notebook", map[string]any{"parentNotebookId": "shared", "name": "API"})
			require.NoError(t, err)
			id := queued.(map[string]any)["proposalId"].(string)
			change(svc, lib, settings)
			before, saved, scope := lib.data.Clone(), settings.value, svc.Get().Books
			_, err = svc.Approve(id)
			require.Error(t, err)
			assert.Equal(t, before, lib.data)
			assert.Equal(t, saved, settings.value)
			assert.Equal(t, scope, svc.Get().Books)
			status, err := svc.Dispatch(session, "proposal_status", map[string]any{"proposalId": id})
			require.NoError(t, err)
			assert.Equal(t, "failed", status.(map[string]any)["status"])
		})
	}
}

func TestDirectNotebookFailureLeavesNoBookOrPermission(t *testing.T) {
	for name, fail := range map[string]func(*notebookLibrary, *notebookSettings){
		"settings save":  func(_ *notebookLibrary, settings *notebookSettings) { settings.fail = true },
		"library commit": func(lib *notebookLibrary, _ *notebookSettings) { lib.failCommit = true },
	} {
		t.Run(name, func(t *testing.T) {
			svc, lib, settings, session := notebookFixture(t)
			fail(lib, settings)
			before, saved, scope := lib.data.Clone(), settings.value, svc.Get().Books
			_, err := svc.Dispatch(session, "create_notebook", map[string]any{"parentNotebookId": "shared", "name": "API"})
			require.Error(t, err)
			assert.Equal(t, before, lib.data)
			assert.Equal(t, saved, settings.value)
			assert.Equal(t, scope, svc.Get().Books)
		})
	}
}

func TestNotebookDirectCapabilitiesFollowCurrentSettings(t *testing.T) {
	svc, _, _, session := notebookFixture(t)
	for name, tc := range map[string]struct{ writes, direct, allowed bool }{
		"both enabled":       {true, true, true},
		"direct disabled":    {true, false, false},
		"proposals disabled": {false, true, false},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := svc.Configure(true, []string{"shared"}, tc.writes, nil, tc.direct)
			require.NoError(t, err)
			out, err := svc.Dispatch(session, "capabilities", nil)
			require.NoError(t, err)
			assert.Equal(t, tc.allowed, out.(map[string]any)["directWrite"])
		})
	}
}

func TestNotebookLimitAndApprovalRace(t *testing.T) {
	t.Run("limit reached after proposal", func(t *testing.T) {
		svc, lib, _, session := notebookFixture(t)
		books := []string{"shared", "other"}
		for i := 0; i < 97; i++ {
			id := fmt.Sprintf("book-%d", i)
			lib.data.Notebooks = append(lib.data.Notebooks, domain.Notebook{ID: id, Name: id})
			books = append(books, id)
		}
		_, err := svc.Configure(true, books, true, nil, true)
		require.NoError(t, err)
		queued, err := svc.Dispatch(session, "propose_create_notebook", map[string]any{"parentNotebookId": "shared", "name": "queued"})
		require.NoError(t, err)
		_, err = svc.Dispatch(session, "create_notebook", map[string]any{"parentNotebookId": "shared", "name": "last"})
		require.NoError(t, err)
		id := queued.(map[string]any)["proposalId"].(string)
		_, err = svc.Approve(id)
		require.ErrorContains(t, err, "limit of 100")
		status, err := svc.Dispatch(session, "proposal_status", map[string]any{"proposalId": id})
		require.NoError(t, err)
		assert.Equal(t, "failed", status.(map[string]any)["status"])
		assert.Len(t, svc.Get().Books, 100)
	})
	t.Run("one hundred shared", func(t *testing.T) {
		svc, lib, _, session := notebookFixture(t)
		books := []string{"shared", "other"}
		for i := 0; i < 98; i++ {
			id := fmt.Sprintf("book-%d", i)
			lib.data.Notebooks = append(lib.data.Notebooks, domain.Notebook{ID: id, Name: id})
			books = append(books, id)
		}
		_, err := svc.Configure(true, books, true, nil, true)
		require.NoError(t, err)
		for _, tool := range []string{"create_notebook", "propose_create_notebook"} {
			_, err = svc.Dispatch(session, tool, map[string]any{"parentNotebookId": "shared", "name": "new"})
			require.ErrorContains(t, err, "limit of 100")
		}
		assert.Len(t, svc.Get().Books, 100)
	})
	t.Run("approved once", func(t *testing.T) {
		svc, lib, _, session := notebookFixture(t)
		queued, err := svc.Dispatch(session, "propose_create_notebook", map[string]any{"parentNotebookId": "shared", "name": "API"})
		require.NoError(t, err)
		id := queued.(map[string]any)["proposalId"].(string)
		var wg sync.WaitGroup
		results := make(chan error, 8)
		for range 8 {
			wg.Add(1)
			go func() { defer wg.Done(); _, err := svc.Approve(id); results <- err }()
		}
		wg.Wait()
		close(results)
		successes := 0
		for err := range results {
			if err == nil {
				successes++
			}
		}
		assert.Equal(t, 1, successes)
		assert.Len(t, lib.data.Notebooks, 4)
	})
}
