package mappings

var (
	ProfileAccessLockedError  = define("profile:access", KindLocked, "Another Dotnote process is using this profile.")
	ProfileDocumentReadError  = define("profile:read", KindInternal, "Could not read your preferences.")
	ProfileDocumentWriteError = define("profile:write", KindInternal, "Could not save your preferences.")
)

var (
	PreferencesInvalidError     = define("profile:preferences", KindInvalid, "Some preferences are not valid.")
	PreferencesFontInvalidError = define("profile:font", KindInvalid, "Enter font names separated by commas.")
	PreferencesShortcutError    = define("profile:shortcuts", KindInvalid, "Use unique Ctrl shortcuts. Standard editing shortcuts are reserved.")
	PreferencesPageSizeError    = define("profile:page-size", KindInvalid, "Invalid PDF page size.")
	PreferencesVimMappingsError = define("profile:vim-mappings", KindInvalid, "Vim mappings are too long.")
	PreferencesWrapModeError    = define("profile:wrap-mode", KindInvalid, "Invalid line wrapping mode.")
	ProfileValueInvalidError    = define("profile:value", KindInvalid, "Could not save that value.")
)

var ProfileRecoveryError = define("profile:recovery", KindInternal, "Could not create the recovery copy of your profile.")
