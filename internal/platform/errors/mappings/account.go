package mappings

var (
	AccountSignedOutError          = define("account:session", KindUnauthorized, "Your Dotnote Cloud session ended. Sign in again to keep syncing.")
	AccountSessionRequiredError    = define("account:required", KindUnauthorized, "Sign in to Dotnote Cloud in Preferences > Profile to use this service.")
	AccountDeviceExpiredError      = define("account:device", KindConflict, "That sign-in code expired or was already used. Start sign-in again.")
	AccountDeviceMissingError      = define("account:device-start", KindConflict, "Start sign-in again, then approve it in the browser.")
	AccountResponseInvalidError    = define("account:response", KindInternal, "Dotnote Cloud returned a sign-in response this app could not use.")
	AccountServiceUnreachableError = define("account:connect", KindInternal, "Could not reach Dotnote Cloud or the sign-in service. Try again later.")
	AccountSettingsInvalidError    = define("account:settings", KindInvalid, "Enter an HTTPS Core URL, or HTTP only for a server on this computer.")
	AccountKeyringLockedError      = define("account:keyring", KindLocked, "Unlock or enable the system keyring before signing in.")
)
