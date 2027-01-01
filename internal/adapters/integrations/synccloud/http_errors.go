package synccloud

import (
	"encoding/json"
	"net/http"
)

func mapStatus(status int, raw []byte) error {
	var payload struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(raw, &payload)
	switch payload.Code {
	case "sync:library:not-found":
		return ErrLibraryMissing
	case "sync:library:exists":
		return ErrLibraryExists
	case "sync:library:mismatch":
		return ErrLibraryMismatch
	case "sync:quota":
		return ErrQuota
	case "sync:access:free-ended":
		return ErrFreeEnded
	case "sync:access:expired", "sync:access:forbidden":
		return ErrPlan
	case "sync:object:not-found":
		return ErrObjectMissing
	case "sync:request:invalid", "sync:request:too-large", "sync:object:invalid":
		return ErrObjectInvalid
	}
	if status == http.StatusUnauthorized {
		return ErrSession
	}
	if status == http.StatusForbidden || status == http.StatusPaymentRequired {
		return ErrPlan
	}
	return ErrTemporary
}
