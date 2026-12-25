package globalshortcuts

import "strings"

type Status struct {
	Available        bool   `json:"available"`
	Message          string `json:"message"`
	ShowHideCommand  string `json:"showHideCommand"`
	QuickNoteCommand string `json:"quickNoteCommand"`
	ShowHideAccel    string `json:"showHideAccel"`
	QuickNoteAccel   string `json:"quickNoteAccel"`
}

func fallbackStatus(profile string, message string) Status {
	profileArg := ""
	if strings.TrimSpace(profile) != "" {
		profileArg = " --user-data-dir " + quoteArgument(profile)
	}
	return Status{
		Available:        false,
		Message:          message,
		ShowHideCommand:  "dotnote --toggle-window" + profileArg,
		QuickNoteCommand: "dotnote --quick-note" + profileArg,
	}
}
