package mappings

var (
	CaptureUnavailableError   = define("capture:connection", KindInternal, "Dotnote is unavailable. Open Dotnote first.")
	CaptureNoResponseError    = define("capture:response", KindInternal, "Dotnote did not respond.")
	CaptureRejectedError      = define("capture:save", KindInternal, "Could not save the quick note.")
	CaptureTooLargeError      = define("capture:size", KindInvalid, "Note is too large.")
	CaptureActionInvalidError = define("capture:action", KindInvalid, "Unknown capture action.")
)
