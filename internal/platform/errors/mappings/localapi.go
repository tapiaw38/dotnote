package mappings

var (
	APIAuthUnauthorizedError = define("api:auth", KindUnauthorized, "Missing or invalid token.")
	APIWriteForbiddenError   = define("api:write", KindForbidden, "The local API is read-only.")
	APIRouteNotFoundError    = define("api:route", KindNotFound, "Not found.")
	APIMethodInvalidError    = define("api:method", KindInvalid, "Method not allowed.")
	APIPortInvalidError      = define("api:port", KindInvalid, "Port must be between 1024 and 65535.")
	APITokenError            = define("api:token", KindInternal, "Unlock or enable the system keyring to store the local API token.")
	APIListenError           = define("api:listen", KindInternal, "Could not start the local API on that port.")
	APISettingsSaveError     = define("api:settings", KindInternal, "Could not save local API settings.")
	NoteVersionInvalidError  = define("note:version", KindInvalid, "A version is required.")
)
