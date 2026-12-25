package domain

import "slices"

type AgentSettings struct {
	RestoreOnLaunch     bool
	Enabled             bool
	Books               []string
	Writes              bool
	DirectWrite         bool
	MuteConnectionSound bool
	MuteProposalSound   bool
}

func (s AgentSettings) AllowsDirectWrite() bool {
	return s.Enabled && s.Writes && s.DirectWrite
}

func (s AgentSettings) SharesNotebook(id string) bool {
	return s.Enabled && slices.Contains(s.Books, id)
}
