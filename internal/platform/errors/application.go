package errors

import (
	"context"
	"encoding/json"
	stderrors "errors"

	"dotnote/internal/platform/errors/mappings"
)

type ApplicationError interface {
	error
	json.Marshaler
	Code() string
	Message() string
	Kind() mappings.Kind
	Cause() error
	Unwrap() error
	IsBasedOn(mappings.ErrorDetails) bool
	AddExtraFields(map[string]any) ApplicationError
	Log(context.Context)
	WithMessage(string) ApplicationError
}

type applicationError struct {
	details     mappings.ErrorDetails
	cause       error
	extraFields map[string]any
}

func NewApplicationError(details mappings.ErrorDetails, cause error) ApplicationError {
	return &applicationError{details: details, cause: cause}
}

func AsApplication(err error) ApplicationError {
	return Wrap(mappings.UnexpectedError, err)
}

func Wrap(fallback mappings.ErrorDetails, err error) ApplicationError {
	if err == nil {
		return nil
	}
	var existing ApplicationError
	if stderrors.As(err, &existing) {
		return existing
	}
	return NewApplicationError(fallback, err)
}

func (e *applicationError) Code() string        { return e.details.Code }
func (e *applicationError) Message() string     { return e.details.Message }
func (e *applicationError) Kind() mappings.Kind { return e.details.Kind }
func (e *applicationError) Error() string       { return e.details.Message }
func (e *applicationError) Cause() error        { return e.cause }
func (e *applicationError) Unwrap() error       { return e.cause }

func (e *applicationError) IsBasedOn(details mappings.ErrorDetails) bool {
	return e.details.Code == details.Code
}

func (e *applicationError) AddExtraFields(fields map[string]any) ApplicationError {
	merged := make(map[string]any, len(e.extraFields)+len(fields))
	for key, value := range e.extraFields {
		merged[key] = value
	}
	for key, value := range fields {
		merged[key] = value
	}
	return &applicationError{details: e.details, cause: e.cause, extraFields: merged}
}

func (e *applicationError) WithMessage(message string) ApplicationError {
	details := e.details
	details.Message = message
	return &applicationError{details: details, cause: e.cause, extraFields: e.extraFields}
}

func (e *applicationError) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}{Code: e.details.Code, Message: e.details.Message})
}
