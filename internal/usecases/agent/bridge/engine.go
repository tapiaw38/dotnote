package bridge

import "dotnote/internal/usecases/foldersync/engine"

//go:generate mockgen -source=engine.go -destination=mocks/engine_mock.go -package=mocks

type Engine interface {
	Get() State
	Configure(enabled bool, books []string, writes bool, restore *bool, direct ...bool) (State, error)
	RestoreSaved() (State, error)
	Suspend()
	Review(id string) (Proposal, error)
	Claim(id string) (Proposal, error)
	Approve(id string) (engine.LinkResult, error)
	Finish(id, outcome, noteID string) error
	MuteConnectionSound(mute bool) (State, error)
	MuteProposalSound(mute bool) (State, error)
	PreviewSound(proposal bool)
	NewSession() string
	DropSession(id string)
	Dispatch(sessionID, tool string, input map[string]any) (any, error)
	Emit()
}
