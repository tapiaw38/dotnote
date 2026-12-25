package respond

import (
	"encoding/json"
	"errors"
	"net/http"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

const maxBodyBytes = 2 << 20

var statusByKind = map[mappings.Kind]int{
	mappings.KindInvalid:      http.StatusBadRequest,
	mappings.KindUnauthorized: http.StatusUnauthorized,
	mappings.KindForbidden:    http.StatusForbidden,
	mappings.KindLocked:       http.StatusForbidden,
	mappings.KindNotFound:     http.StatusNotFound,
	mappings.KindConflict:     http.StatusConflict,
}

func JSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func Status(kind mappings.Kind) int {
	if status, ok := statusByKind[kind]; ok {
		return status
	}
	return http.StatusInternalServerError
}

func Error(w http.ResponseWriter, r *http.Request, err apperrors.ApplicationError) {
	err = err.AddExtraFields(map[string]any{"method": r.Method, "path": r.URL.Path})
	err.Log(r.Context())
	JSON(w, Status(err.Kind()), err)
}

func MethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	err := apperrors.NewApplicationError(mappings.APIMethodInvalidError, errors.New(r.Method))
	err.Log(r.Context())
	JSON(w, http.StatusMethodNotAllowed, err)
}

func Decode(w http.ResponseWriter, r *http.Request, target any) apperrors.ApplicationError {
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(target)
	if err != nil {
		return apperrors.NewApplicationError(mappings.RequestInvalidError, err)
	}
	return nil
}
