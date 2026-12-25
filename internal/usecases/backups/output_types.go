package backups

import "dotnote/internal/usecases/backups/engine"

type AutomaticStatusOutputData struct {
	Folder    *string `json:"folder"`
	File      *string `json:"file"`
	Enabled   bool    `json:"enabled"`
	LastSaved *int64  `json:"lastSaved"`
	Problem   string  `json:"problem"`
	Working   bool    `json:"working"`
	Paused    bool    `json:"paused"`
}

func ToAutomaticStatusOutputData(status engine.AutomaticStatus) AutomaticStatusOutputData {
	return AutomaticStatusOutputData(status)
}
