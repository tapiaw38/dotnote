package aiassistant

import "dotnote/internal/platform/appcontext"

type Usecases struct {
	GetState         GetStateUsecase
	Save             SaveUsecase
	Remove           RemoveUsecase
	SetSuggestions   SetSuggestionsUsecase
	SetLinkedContext SetLinkedContextUsecase
	TestProvider     TestProviderUsecase
	Rewrite          RewriteUsecase
	Suggest          SuggestUsecase
	CancelSuggestion CancelSuggestionUsecase
}

func NewUsecases(contextFactory appcontext.Factory) Usecases {
	return Usecases{
		GetState:         NewGetStateUsecase(contextFactory),
		Save:             NewSaveUsecase(contextFactory),
		Remove:           NewRemoveUsecase(contextFactory),
		SetSuggestions:   NewSetSuggestionsUsecase(contextFactory),
		SetLinkedContext: NewSetLinkedContextUsecase(contextFactory),
		TestProvider:     NewTestProviderUsecase(contextFactory),
		Rewrite:          NewRewriteUsecase(contextFactory),
		Suggest:          NewSuggestUsecase(contextFactory),
		CancelSuggestion: NewCancelSuggestionUsecase(contextFactory),
	}
}
