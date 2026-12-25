package profiledata

import (
	"encoding/json"
	"errors"

	"dotnote/internal/adapters/datasources/profilefiles"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

var errInvalidDocument = errors.New("profile document is not a JSON object")

func parseDocument(data []byte) (map[string]json.RawMessage, apperrors.ApplicationError) {
	if len(data) == 0 {
		return map[string]json.RawMessage{}, nil
	}
	var document map[string]json.RawMessage
	if err := json.Unmarshal(data, &document); err != nil || document == nil {
		return nil, apperrors.NewApplicationError(mappings.ProfileDocumentReadError, errInvalidDocument)
	}
	return document, nil
}

func readDocument(app *appcontext.Context, name string) (map[string]json.RawMessage, apperrors.ApplicationError) {
	data, err := app.Repositories.Profile.Read(name)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.ProfileDocumentReadError, err)
	}
	return parseDocument(data)
}

func writeDocument(app *appcontext.Context, name string, current, patch map[string]json.RawMessage) apperrors.ApplicationError {
	for key, value := range patch {
		if len(value) == 0 || !json.Valid(value) {
			return apperrors.NewApplicationError(mappings.ProfileValueInvalidError, nil)
		}
		current[key] = value
	}
	data, err := json.MarshalIndent(current, "", "  ")
	if err != nil {
		return apperrors.NewApplicationError(mappings.ProfileDocumentWriteError, err)
	}
	if err := app.Repositories.Profile.Write(name, append(data, '\n')); err != nil {
		return apperrors.NewApplicationError(mappings.ProfileDocumentWriteError, err)
	}
	return nil
}

func rawValues(values any) (map[string]json.RawMessage, apperrors.ApplicationError) {
	encoded, err := json.Marshal(values)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.ProfileValueInvalidError, err)
	}
	raw := map[string]json.RawMessage{}
	if err := json.Unmarshal(encoded, &raw); err != nil {
		return nil, apperrors.NewApplicationError(mappings.ProfileValueInvalidError, err)
	}
	return raw, nil
}

func mergeSettings(current map[string]json.RawMessage, patch map[string]any) (domain.WorkspaceSettings, map[string]json.RawMessage, apperrors.ApplicationError) {
	var none domain.WorkspaceSettings
	previous, err := json.Marshal(current)
	if err != nil {
		return none, nil, apperrors.NewApplicationError(mappings.ProfileDocumentReadError, err)
	}
	rawPatch, appErr := rawValues(patch)
	if appErr != nil {
		return none, nil, appErr
	}
	settings, err := profilefiles.UpdateWorkspaceSettingsJSON(previous, rawPatch)
	if err != nil {
		return none, nil, apperrors.NewApplicationError(preferencesError(err), err)
	}
	encoded, err := profilefiles.MarshalWorkspaceSettings(settings)
	if err != nil {
		return none, nil, apperrors.NewApplicationError(mappings.ProfileValueInvalidError, err)
	}
	values := map[string]json.RawMessage{}
	if err := json.Unmarshal(encoded, &values); err != nil {
		return none, nil, apperrors.NewApplicationError(mappings.ProfileValueInvalidError, err)
	}
	return settings, values, nil
}

func preferencesError(err error) mappings.ErrorDetails {
	switch {
	case errors.Is(err, domain.ErrInvalidFontFamily):
		return mappings.PreferencesFontInvalidError
	case errors.Is(err, domain.ErrInvalidShortcuts):
		return mappings.PreferencesShortcutError
	case errors.Is(err, domain.ErrInvalidPageSize):
		return mappings.PreferencesPageSizeError
	case errors.Is(err, domain.ErrVimMappingsTooLong):
		return mappings.PreferencesVimMappingsError
	case errors.Is(err, domain.ErrInvalidWrapMode):
		return mappings.PreferencesWrapModeError
	}
	return mappings.PreferencesInvalidError
}

func readOnboarding(app *appcontext.Context) (OnboardingOutputData, apperrors.ApplicationError) {
	state := OnboardingOutputData{Completed: []string{}}
	data, err := app.Repositories.Profile.Read(profilefiles.OnboardingDocument)
	if err != nil {
		return state, apperrors.NewApplicationError(mappings.ProfileDocumentReadError, err)
	}
	if len(data) == 0 {
		return state, nil
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return state, apperrors.NewApplicationError(mappings.ProfileDocumentReadError, err)
	}
	if state.Completed == nil {
		state.Completed = []string{}
	}
	return state, nil
}

func validOnboardingStep(value string) bool {
	switch value {
	case "note", "notebook", "template", "quick":
		return true
	}
	return false
}
