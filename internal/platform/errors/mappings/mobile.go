package mappings

var (
	MobileMethodNotFoundError  = define("mobile:method", KindNotFound, "This method is not available.")
	MobileRequestInvalidError  = define("mobile:request", KindInvalid, "The request is not valid.")
	MobileCallInternalError    = define("mobile:call", KindInternal, "The request could not be completed.")
	MobileCoreClosedError      = define("mobile:core", KindConflict, "Dotnote is closed.")
	MobileProfileInvalidError  = define("mobile:profile", KindInvalid, "Choose a profile directory.")
	MobileTimezoneInvalidError = define("mobile:timezone", KindInvalid, "Choose a valid time zone.")
	MobileSecretsMissingError  = define("mobile:secrets", KindInvalid, "A secret store is required.")
	MobileMediaMissingError    = define("mobile:media", KindNotFound, "Attachment not found.")
)
