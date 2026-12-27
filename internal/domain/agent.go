package domain

type AgentSettings struct {
	RestoreOnLaunch      bool
	Enabled              bool
	Books                []string
	Writes               bool
	DirectWrite          bool
	ShareCustomTemplates bool
	MuteConnectionSound  bool
	MuteProposalSound    bool
}

func (s AgentSettings) AllowsDirectWrite() bool {
	return s.Enabled && s.Writes && s.DirectWrite
}
