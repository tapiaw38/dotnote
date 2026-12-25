package mappings

type Kind string

const (
	KindInvalid      Kind = "invalid"
	KindUnauthorized Kind = "unauthorized"
	KindForbidden    Kind = "forbidden"
	KindLocked       Kind = "locked"
	KindNotFound     Kind = "not-found"
	KindConflict     Kind = "conflict"
	KindInternal     Kind = "internal"
)

type ErrorDetails struct {
	Code    string
	Kind    Kind
	Message string
}

func define(domainAction string, kind Kind, message string) ErrorDetails {
	return ErrorDetails{Code: domainAction + ":" + string(kind), Kind: kind, Message: message}
}
