package domain

type AIProvider struct {
	ID         string
	Name       string
	Model      string
	FastModel  string
	URL        string
	Auth       string
	Custom     bool
	Configured bool
}

type AIConfig struct {
	Active             string
	Pending            string
	PendingSuggestions bool
	Suggestions        bool
	LinkedContext      bool
	Providers          []AIProvider
}

func (p AIProvider) IsCustom() bool { return p.Custom }

func (c AIConfig) ActiveProvider() *AIProvider {
	for i := range c.Providers {
		if c.Providers[i].ID == c.Active {
			return &c.Providers[i]
		}
	}
	return nil
}
