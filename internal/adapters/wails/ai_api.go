package wailsadapter

import (
	"context"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/aiassistant"
)

type (
	AIAPI struct {
		usecases aiassistant.Usecases
		access   *profileAccess
	}

	SaveAIProviderRequest struct {
		Provider  string `json:"provider"`
		Name      string `json:"name"`
		URL       string `json:"url"`
		Auth      string `json:"auth"`
		Model     string `json:"model"`
		FastModel string `json:"fastModel"`
		Key       string `json:"key"`
	}

	RemoveAIProviderRequest struct {
		ID string `json:"id"`
	}

	TestAIProviderRequest struct {
		ID string `json:"id"`
	}

	RewriteRequest struct {
		Provider    string `json:"provider"`
		Instruction string `json:"instruction"`
		Selection   string `json:"selection"`
	}

	SuggestRequest struct {
		ID      string   `json:"id,omitempty"`
		Title   string   `json:"title,omitempty"`
		Heading string   `json:"heading,omitempty"`
		Before  string   `json:"before"`
		After   string   `json:"after"`
		NoteID  string   `json:"noteId,omitempty"`
		Links   []string `json:"links,omitempty"`
	}

	CancelSuggestionRequest struct {
		ID string `json:"id"`
	}

	SetLinkedContextRequest struct {
		Enabled bool `json:"enabled"`
	}

	SetSuggestionsRequest struct {
		Enabled bool `json:"enabled"`
	}
)

func NewAIAPI(usecases aiassistant.Usecases) *AIAPI {
	return newAIAPI(usecases, &profileAccess{})
}

func newAIAPI(usecases aiassistant.Usecases, access *profileAccess) *AIAPI {
	return &AIAPI{usecases: usecases, access: access}
}

func (a *AIAPI) Get() (*aiassistant.GetStateOutput, error) {
	return respond(a.access, func(ctx context.Context) (*aiassistant.GetStateOutput, apperrors.ApplicationError) {
		return a.usecases.GetState.Execute(ctx, aiassistant.GetStateInput{})
	})
}

func (a *AIAPI) Save(request SaveAIProviderRequest) (*aiassistant.SaveOutput, error) {
	return respond(a.access, func(ctx context.Context) (*aiassistant.SaveOutput, apperrors.ApplicationError) {
		return a.usecases.Save.Execute(ctx, aiassistant.SaveInput{Provider: request.Provider, Name: request.Name, URL: request.URL, Auth: request.Auth, Model: request.Model, FastModel: request.FastModel, Key: request.Key})
	})
}

func (a *AIAPI) Remove(request RemoveAIProviderRequest) (*aiassistant.RemoveOutput, error) {
	return respond(a.access, func(ctx context.Context) (*aiassistant.RemoveOutput, apperrors.ApplicationError) {
		return a.usecases.Remove.Execute(ctx, aiassistant.RemoveInput{ProviderID: request.ID})
	})
}

func (a *AIAPI) Test(request TestAIProviderRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*aiassistant.TestProviderOutput, apperrors.ApplicationError) {
		return a.usecases.TestProvider.Execute(ctx, aiassistant.TestProviderInput{ProviderID: request.ID})
	})
	return err
}

func (a *AIAPI) Rewrite(request RewriteRequest) (*aiassistant.RewriteOutput, error) {
	return respond(a.access, func(ctx context.Context) (*aiassistant.RewriteOutput, apperrors.ApplicationError) {
		return a.usecases.Rewrite.Execute(ctx, aiassistant.RewriteInput{Provider: request.Provider, Instruction: request.Instruction, Selection: request.Selection})
	})
}

func (a *AIAPI) Suggest(request SuggestRequest) (*aiassistant.SuggestOutput, error) {
	return respond(a.access, func(ctx context.Context) (*aiassistant.SuggestOutput, apperrors.ApplicationError) {
		return a.usecases.Suggest.Execute(ctx, aiassistant.SuggestInput{ID: request.ID, Title: request.Title, Heading: request.Heading, Before: request.Before, After: request.After, NoteID: request.NoteID, Links: request.Links})
	})
}

func (a *AIAPI) CancelSuggestion(request CancelSuggestionRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*aiassistant.CancelSuggestionOutput, apperrors.ApplicationError) {
		return a.usecases.CancelSuggestion.Execute(ctx, aiassistant.CancelSuggestionInput{SuggestionID: request.ID})
	})
	return err
}

func (a *AIAPI) SetSuggestions(request SetSuggestionsRequest) (*aiassistant.SetSuggestionsOutput, error) {
	return respond(a.access, func(ctx context.Context) (*aiassistant.SetSuggestionsOutput, apperrors.ApplicationError) {
		return a.usecases.SetSuggestions.Execute(ctx, aiassistant.SetSuggestionsInput{Enabled: request.Enabled})
	})
}

func (a *AIAPI) SetLinkedContext(request SetLinkedContextRequest) (*aiassistant.SetLinkedContextOutput, error) {
	return respond(a.access, func(ctx context.Context) (*aiassistant.SetLinkedContextOutput, apperrors.ApplicationError) {
		return a.usecases.SetLinkedContext.Execute(ctx, aiassistant.SetLinkedContextInput{Enabled: request.Enabled})
	})
}
