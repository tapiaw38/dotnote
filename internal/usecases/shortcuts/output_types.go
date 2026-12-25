package shortcuts

import "dotnote/internal/adapters/globalshortcuts"

type StatusOutputData struct {
	Available        bool   `json:"available"`
	Message          string `json:"message"`
	ShowHideCommand  string `json:"showHideCommand"`
	QuickNoteCommand string `json:"quickNoteCommand"`
	ShowHideAccel    string `json:"showHideAccel"`
	QuickNoteAccel   string `json:"quickNoteAccel"`
}

func toStatusOutputData(status globalshortcuts.Status) StatusOutputData {
	return StatusOutputData(status)
}
