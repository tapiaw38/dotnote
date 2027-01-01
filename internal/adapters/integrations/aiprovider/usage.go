package aiprovider

import (
	"encoding/json"
	"net/http"
	"strings"
)

func responseError(request Request, status int, data []byte) error {
	var payload struct {
		Code  string `json:"code"`
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	_ = json.Unmarshal(data, &payload)
	code := payload.Code
	if code == "" {
		code = payload.Error.Code
	}
	account := request.Provider.ID == "dotnote" || request.Provider.Auth == "account"
	switch {
	case code == "ai:usage:free":
		return ErrFreeUsageLimit
	case strings.HasPrefix(code, "ai:usage") || status == http.StatusPaymentRequired:
		return ErrUsageLimit
	case account && (status == http.StatusUnauthorized || strings.HasPrefix(code, "ai:account") || strings.HasPrefix(code, "account:")):
		return ErrAccountNeeded
	case code == "ai:entitlement:free-ended":
		return ErrFreeMonthEnded
	case account && (strings.HasPrefix(code, "ai:entitlement") || status == http.StatusForbidden):
		return ErrEntitlement
	}
	return statusError(status)
}
