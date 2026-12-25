package localapi

import (
	"crypto/rand"
	"encoding/hex"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

const (
	tokenSecret = "token"
	tokenBytes  = 32
)

func loadToken(app *appcontext.Context) string {
	if token := app.Integrations.LocalAPI.Token(); token != "" {
		return token
	}
	token, err := app.Integrations.LocalAPISecrets.Get(tokenSecret)
	if err != nil {
		return ""
	}
	app.Integrations.LocalAPI.SetToken(token)
	return token
}

func storeNewToken(app *appcontext.Context) apperrors.ApplicationError {
	random := make([]byte, tokenBytes)
	if _, err := rand.Read(random); err != nil {
		return apperrors.NewApplicationError(mappings.APITokenError, err)
	}
	token := hex.EncodeToString(random)
	if err := app.Integrations.LocalAPISecrets.Set(tokenSecret, token); err != nil {
		return apperrors.NewApplicationError(mappings.APITokenError, err)
	}
	app.Integrations.LocalAPI.SetToken(token)
	return nil
}

func ensureToken(app *appcontext.Context) apperrors.ApplicationError {
	if loadToken(app) != "" {
		return nil
	}
	return storeNewToken(app)
}

func start(app *appcontext.Context, settings domain.LocalAPISettings) apperrors.ApplicationError {
	app.Integrations.LocalAPI.SetReadOnly(settings.ReadOnly)
	if !settings.Enabled {
		return nil
	}
	if err := app.Integrations.LocalAPI.Start(settings.Port); err != nil {
		return apperrors.NewApplicationError(mappings.APIListenError, err)
	}
	return nil
}

func currentState(app *appcontext.Context) StateOutputData {
	return toStateOutputData(app.Repositories.LocalAPI.Load(), loadToken(app), app.Integrations.LocalAPI.Address())
}
