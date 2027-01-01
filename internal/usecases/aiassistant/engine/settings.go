package engine

import (
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"net/url"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

const dotnoteModel = "dotnote-ai-chat"

func (s *Service) normalize() {
	out := []Provider{{ID: "anthropic", Name: "Anthropic (Claude)", Model: "claude-sonnet-4-6", FastModel: "claude-haiku-4-5"}, {ID: "openai", Name: "OpenAI (ChatGPT)", Model: "gpt-5-mini", FastModel: "gpt-5-mini"}, {ID: "dotnote", Name: "Dotnote AI", Model: dotnoteModel, FastModel: dotnoteModel, Auth: "account"}}
	for _, p := range s.config.Providers {
		if p.Custom && validModel(p.Model) && validURL(p.URL) && (p.Auth == "bearer" || p.Auth == "api-key") {
			out = append(out, p)
		} else if !p.Custom && (p.ID == "anthropic" || p.ID == "openai" || p.ID == "dotnote") {
			for i := range out {
				if out[i].ID == p.ID {
					if p.ID != "dotnote" {
						out[i].Model = p.Model
						out[i].FastModel = p.FastModel
					}
					out[i].Configured = p.Configured
					out[i].URL = p.URL
					out[i].Auth = p.Auth
				}
			}
		}
	}
	s.config.Providers = out
	if p := s.provider(s.config.Active); s.config.Active != "" && (p == nil || !p.Configured) {
		s.config.Active = ""
		s.config.Suggestions = false
	}
	if s.config.Active == "" || !s.config.Suggestions {
		s.config.LinkedContext = false
	}
	if s.config.Pending != "" && (s.provider(s.config.Pending) == nil || s.provider(s.config.Pending).Configured) {
		s.config.Pending, s.config.PendingSuggestions = "", false
	}
}

func (s *Service) Save(in SaveInput) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !validModel(in.Model) {
		return s.state(), apperrors.NewApplicationError(mappings.AIModelInvalidError, nil)
	}
	id := in.Provider
	var p Provider
	old := s.provider(id)
	if id == "__new__" {
		if strings.TrimSpace(in.Name) == "" || len(strings.TrimSpace(in.Name)) > 80 {
			return s.state(), apperrors.NewApplicationError(mappings.AIProviderNameInvalidError, nil)
		}
		u, err := url.Parse(strings.TrimSpace(in.URL))
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return s.state(), apperrors.NewApplicationError(mappings.AIBaseURLInvalidError, nil)
		}
		id = "custom-" + randomID()
		p = Provider{ID: id, Name: strings.TrimSpace(in.Name), URL: u.String(), Auth: in.Auth, Custom: true}
	} else if old != nil {
		p = *old
	} else {
		return s.state(), apperrors.NewApplicationError(mappings.AIProviderNotFoundError, nil)
	}
	if p.Custom && p.Auth != "api-key" {
		p.Auth = "bearer"
	}
	if strings.TrimSpace(in.FastModel) != "" {
		if !validModel(in.FastModel) {
			return s.state(), apperrors.NewApplicationError(mappings.AIFastModelInvalidError, nil)
		}
		p.FastModel = in.FastModel
	} else if p.FastModel == "" {
		p.FastModel = in.Model
	}
	p.Model = in.Model
	if p.ID == "dotnote" {
		if s.account == nil || !s.account.SignedIn() {
			return s.state(), apperrors.NewApplicationError(mappings.AIAccountNeededError, nil)
		}
		p.Auth = "account"
		p.Name = "Dotnote AI"
		p.Model, p.FastModel = dotnoteModel, dotnoteModel
	} else if strings.TrimSpace(in.Key) != "" {
		if !validKey(strings.TrimSpace(in.Key)) {
			return s.state(), apperrors.NewApplicationError(mappings.AIKeyInvalidError, nil)
		}
		if err := s.secrets.Set(id, strings.TrimSpace(in.Key)); err != nil {
			return s.state(), apperrors.NewApplicationError(mappings.AIKeyringLockedError, nil)
		}
	} else if !p.Configured {
		return s.state(), apperrors.NewApplicationError(mappings.AIKeyRequiredError, nil)
	}
	p.Configured = true
	replaced := false
	for i := range s.config.Providers {
		if s.config.Providers[i].ID == id {
			s.config.Providers[i] = p
			replaced = true
		}
	}
	if !replaced {
		s.config.Providers = append(s.config.Providers, p)
	}
	s.config.Active = id
	s.config.Suggestions = false
	s.config.LinkedContext = false
	if s.config.Pending == id {
		s.config.Suggestions = s.config.PendingSuggestions
	}
	if s.config.Pending == id || s.provider(s.config.Pending) == nil {
		s.config.Pending, s.config.PendingSuggestions = "", false
	}
	if err := s.repo.Save(s.config); err != nil {
		return s.state(), apperrors.NewApplicationError(mappings.AISettingsSaveError, nil)
	}
	s.cancelLocked()
	return s.state(), nil
}

func (s *Service) Remove(id string) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.provider(id)
	if p == nil {
		return s.state(), apperrors.NewApplicationError(mappings.AIProviderNotFoundError, nil)
	}
	if p.Configured && p.ID != "dotnote" {
		if err := s.secrets.Delete(id); err != nil {
			return s.state(), apperrors.NewApplicationError(mappings.AIKeyRemoveError, nil)
		}
	}
	out := s.config.Providers[:0]
	for _, x := range s.config.Providers {
		if x.ID != id {
			out = append(out, x)
		}
	}
	s.config.Providers = out
	if s.config.Active == id {
		s.config.Active = ""
		s.config.Suggestions = false
		s.config.LinkedContext = false
		s.cancelLocked()
	}
	if err := s.repo.Save(s.config); err != nil {
		return s.state(), apperrors.NewApplicationError(mappings.AISettingsSaveError, nil)
	}
	return s.state(), nil
}

var modelPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_./:-]{0,127}$`)

func validModel(v string) bool { return modelPattern.MatchString(v) }

func validKey(v string) bool {
	if len(v) < 8 || len(v) > 512 {
		return false
	}
	for _, r := range v {
		if r < 0x21 || r > 0x7e {
			return false
		}
	}
	return true
}

func validURL(v string) bool {
	u, e := url.Parse(v)
	return e == nil && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https")
}

func randomID() string { return uuid.NewString() }
