package mappings

var (
	SyncQuotaExceededError     = define("sync:quota", KindForbidden, "Your Dotnote Cloud storage is full.")
	SyncAccessDeniedError      = define("sync:access", KindUnauthorized, "The sync server rejected the credentials. Update them in Preferences.")
	SyncTargetUnreachableError = define("sync:connect", KindInternal, "Could not reach the sync server. Dotnote will try again.")
	SyncObjectInvalidError     = define("sync:object", KindInvalid, "That cloud object name is not valid.")
	SyncEntitlementError       = define("sync:plan", KindForbidden, "Cloud Sync is not included in your current plan.")
)
