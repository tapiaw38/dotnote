package engine

import (
	"context"
	"dotnote/internal/adapters/integrations/aiprovider"
	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"sync"
	"time"
)

type Provider = domain.AIProvider

type State struct {
	Active        string     `json:"active"`
	Pending       string     `json:"pending,omitempty"`
	Suggestions   bool       `json:"suggestions"`
	LinkedContext bool       `json:"linkedContext"`
	Providers     []Provider `json:"providers"`
}

type Config = domain.AIConfig

type Repository interface {
	Load() (Config, error)
	Save(Config) error
}

type Secrets interface {
	Get(string) (string, error)
	Set(string, string) error
	Delete(string) error
}

type Service struct {
	mu            sync.Mutex
	repo          Repository
	secrets       Secrets
	client        aiprovider.Client
	config        Config
	busy          bool
	suggestCancel context.CancelFunc
	suggestSeq    uint64
	suggestID     string
	suggestLimit  time.Duration
	linkedLimit   time.Duration
}

type SaveInput struct {
	Provider  string `json:"provider"`
	Name      string `json:"name"`
	URL       string `json:"url"`
	Auth      string `json:"auth"`
	Model     string `json:"model"`
	FastModel string `json:"fastModel"`
	Key       string `json:"key"`
}

type RewriteInput struct {
	Provider    string `json:"provider"`
	Instruction string `json:"instruction"`
	Selection   string `json:"selection"`
}

type SuggestInput struct {
	ID      string       `json:"id,omitempty"`
	Title   string       `json:"title,omitempty"`
	Heading string       `json:"heading,omitempty"`
	Before  string       `json:"before"`
	After   string       `json:"after"`
	Linked  LinkedSource `json:"-"`
}

func New(repo Repository, secrets Secrets, provider aiprovider.Client) *Service {
	c, _ := repo.Load()
	s := &Service{repo: repo, secrets: secrets, client: provider, config: c}
	s.normalize()
	return s
}

func (s *Service) provider(id string) *Provider {
	for i := range s.config.Providers {
		if s.config.Providers[i].ID == id {
			return &s.config.Providers[i]
		}
	}
	return nil
}

func (s *Service) Get() State { s.mu.Lock(); defer s.mu.Unlock(); return s.state() }

func (s *Service) state() State {
	return State{Active: s.config.Active, Pending: s.config.Pending, Suggestions: s.config.Suggestions, LinkedContext: s.config.LinkedContext, Providers: append([]Provider(nil), s.config.Providers...)}
}

func (s *Service) SetSuggestions(enabled bool) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if enabled && (s.config.Active == "" || s.provider(s.config.Active) == nil) {
		return s.state(), apperrors.NewApplicationError(mappings.AINoActiveProviderError, nil)
	}
	s.config.Suggestions = enabled
	if !enabled {
		s.config.LinkedContext = false
		s.cancelLocked()
	}
	if err := s.repo.Save(s.config); err != nil {
		return s.state(), apperrors.NewApplicationError(mappings.AISuggestionsSaveError, nil)
	}
	return s.state(), nil
}

func (s *Service) SetLinkedContext(enabled bool) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if enabled && (s.provider(s.config.Active) == nil || !s.config.Suggestions) {
		return s.state(), apperrors.NewApplicationError(mappings.AILinkedContextUnavailableError, nil)
	}
	s.config.LinkedContext = enabled
	if !enabled {
		s.cancelLocked()
	}
	if err := s.repo.Save(s.config); err != nil {
		return s.state(), apperrors.NewApplicationError(mappings.AISuggestionsSaveError, nil)
	}
	return s.state(), nil
}

func (s *Service) Test(ctx context.Context, id string) error {
	p, key, err := s.requestCredential(id)
	if err != nil {
		return err
	}
	_, err = s.request(ctx, *p, key, "test", true)
	return err
}

func (s *Service) requestCredential(id string) (*Provider, string, error) {
	s.mu.Lock()
	p := s.provider(id)
	if p == nil || !p.Configured {
		s.mu.Unlock()
		return nil, "", apperrors.NewApplicationError(mappings.AINotConfiguredError, nil)
	}
	copy := *p
	s.mu.Unlock()
	key, err := s.secrets.Get(id)
	if err != nil || !validKey(key) {
		return nil, "", apperrors.NewApplicationError(mappings.AIKeyUnreadableError, nil)
	}
	return &copy, key, nil
}

func (s *Service) request(ctx context.Context, p Provider, key, prompt string, test bool) (string, error) {
	request := aiprovider.Request{Provider: p, Key: key, System: rewritePrompt, Prompt: prompt}
	if test {
		request.Purpose = aiprovider.PurposeTest
		request.Prompt = "Reply with the word OK."
		request.System = "This is a connection test. Do not use any tools."
	}
	return s.complete(ctx, request)
}

func (s *Service) complete(ctx context.Context, request aiprovider.Request) (string, error) {
	text, err := s.client.Complete(ctx, request)
	if err != nil {
		return "", providerError(err)
	}
	return text, nil
}
