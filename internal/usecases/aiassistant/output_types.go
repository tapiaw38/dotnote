package aiassistant

import "dotnote/internal/usecases/aiassistant/engine"

type (
	ProviderOutputData struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		Model      string `json:"model"`
		FastModel  string `json:"fastModel"`
		URL        string `json:"url,omitempty"`
		Auth       string `json:"auth,omitempty"`
		Custom     bool   `json:"custom,omitempty"`
		Configured bool   `json:"configured"`
	}

	StateOutputData struct {
		Active         string               `json:"active"`
		Pending        string               `json:"pending,omitempty"`
		Suggestions    bool                 `json:"suggestions"`
		LinkedContext  bool                 `json:"linkedContext"`
		Providers      []ProviderOutputData `json:"providers"`
		UsageRemaining string               `json:"usageRemaining,omitempty"`
		UsageReset     string               `json:"usageReset,omitempty"`
	}
)

func toStateOutputData(state engine.State) StateOutputData {
	var providers []ProviderOutputData
	for _, provider := range state.Providers {
		providers = append(providers, ProviderOutputData(provider))
	}
	return StateOutputData{Active: state.Active, Pending: state.Pending, Suggestions: state.Suggestions, LinkedContext: state.LinkedContext, Providers: providers, UsageRemaining: state.UsageRemaining, UsageReset: state.UsageReset}
}
