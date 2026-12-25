package mappings

var (
	UnexpectedError         = define("common:internal", KindInternal, "An unexpected error occurred.")
	RequestInvalidError     = define("common:request", KindInvalid, "The request is not valid.")
	RequestTooLargeError    = define("common:body", KindInvalid, "The request body is too large.")
	ServiceUnavailableError = define("common:service", KindInternal, "This feature is not available.")
	DesktopNotReadyError    = define("common:desktop", KindInternal, "The desktop is not ready yet.")
	RequestCanceledError    = define("common:request", KindConflict, "The request was canceled.")
)

var ShortcutRegisterError = define("shortcut:register", KindInternal, "Could not register the global shortcuts.")
