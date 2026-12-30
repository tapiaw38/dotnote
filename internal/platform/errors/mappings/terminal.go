package mappings

var (
	TerminalSettingsLoadError = define("terminal:settings-load", KindInternal, "Could not load terminal command settings.")
	TerminalSettingsSaveError = define("terminal:settings-save", KindInternal, "Could not save terminal command settings.")
	TerminalDisabledError     = define("terminal:access", KindForbidden, "Enable terminal commands in Preferences → Integrations.")
)
