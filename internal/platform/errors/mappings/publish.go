package mappings

var (
	PublishTokenInvalidError  = define("publish:token", KindInvalid, "Enter a valid GitHub token.")
	PublishKeyringLockedError = define("publish:keyring", KindLocked, "Unlock or enable the system keyring to store the GitHub token.")
	PublishDisconnectError    = define("publish:disconnect", KindInternal, "Could not remove the GitHub token from the system keyring.")
	PublishNotConnectedError  = define("publish:connection", KindForbidden, "Connect GitHub in Preferences before publishing.")
	PublishUnreachableError   = define("publish:network", KindInternal, "GitHub could not be reached.")
	PublishUnreadableError    = define("publish:response", KindInternal, "GitHub returned an unreadable response.")
	PublishEmptyError         = define("publish:content", KindInvalid, "Nothing to publish.")
	PublishTooLargeError      = define("publish:content-size", KindInvalid, "Note HTML is too large to publish.")
	PublishGistGoneError      = define("publish:gist", KindNotFound, "The published Gist no longer exists. Unpublish it and publish again.")
	PublishNoIDError          = define("publish:gist-id", KindInternal, "GitHub returned no Gist ID.")
	PublishNotPublishedError  = define("publish:state", KindConflict, "This note is not published.")
	PublishFailedError        = define("publish:request", KindInternal, "GitHub publishing failed.")
)
