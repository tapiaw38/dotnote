//go:build !android && !ios

package wailsadapter

import (
	"context"
	"dotnote/internal/adapters/chime"
	"dotnote/internal/adapters/integrations/agentsocket"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/agent"
	"dotnote/internal/usecases/agent/bridge"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type (
	AgentAPI struct {
		usecases agent.Usecases
		access   *profileAccess
		bridge   *bridge.Service
		socket   agentsocket.Socket
	}

	ConfigureAgentRequest struct {
		Enabled              bool     `json:"enabled"`
		Books                []string `json:"books"`
		AllowProposals       bool     `json:"allowProposals"`
		DirectWrite          bool     `json:"directWrite"`
		ShareCustomTemplates *bool    `json:"shareCustomTemplates"`
		RestoreOnLaunch      *bool    `json:"restoreOnLaunch"`
	}

	ReviewProposalRequest struct {
		ID string `json:"id"`
	}

	AcceptProposalRequest struct {
		ID string `json:"id"`
	}

	ApproveProposalRequest struct {
		ID string `json:"id"`
	}

	SetConnectionSoundRequest struct {
		Enabled bool `json:"enabled"`
	}

	SetProposalSoundRequest struct {
		Enabled bool `json:"enabled"`
	}

	RejectProposalRequest struct {
		ID string `json:"id"`
	}
)

func NewAgentAPI(usecases agent.Usecases) *AgentAPI {
	return newAgentAPI(usecases, nil, nil, &profileAccess{})
}

func newAgentAPI(usecases agent.Usecases, engine *bridge.Service, socket agentsocket.Socket, access *profileAccess) *AgentAPI {
	return &AgentAPI{usecases: usecases, access: access, bridge: engine, socket: socket}
}

func (a *AgentAPI) Get() (*agent.GetStateOutput, error) {
	return respond(a.access, func(ctx context.Context) (*agent.GetStateOutput, apperrors.ApplicationError) {
		return a.usecases.GetState.Execute(ctx, agent.GetStateInput{})
	})
}

func (a *AgentAPI) Configure(request ConfigureAgentRequest) (*agent.ConfigureOutput, error) {
	return respond(a.access, func(ctx context.Context) (*agent.ConfigureOutput, apperrors.ApplicationError) {
		return a.usecases.Configure.Execute(ctx, agent.ConfigureInput{Enabled: request.Enabled, Books: request.Books, AllowProposals: request.AllowProposals, DirectWrite: request.DirectWrite, ShareCustomTemplates: request.ShareCustomTemplates, RestoreOnLaunch: request.RestoreOnLaunch})
	})
}

func (a *AgentAPI) Review(request ReviewProposalRequest) (*agent.ReviewOutput, error) {
	return respond(a.access, func(ctx context.Context) (*agent.ReviewOutput, apperrors.ApplicationError) {
		return a.usecases.Review.Execute(ctx, agent.ReviewInput{ProposalID: request.ID})
	})
}

func (a *AgentAPI) Accept(request AcceptProposalRequest) (*agent.AcceptOutput, error) {
	return respond(a.access, func(ctx context.Context) (*agent.AcceptOutput, apperrors.ApplicationError) {
		return a.usecases.Accept.Execute(ctx, agent.AcceptInput{ProposalID: request.ID})
	})
}

func (a *AgentAPI) Approve(request ApproveProposalRequest) (*agent.ApproveOutput, error) {
	return respond(a.access, func(ctx context.Context) (*agent.ApproveOutput, apperrors.ApplicationError) {
		return a.usecases.Approve.Execute(ctx, agent.ApproveInput{ProposalID: request.ID})
	})
}

func (a *AgentAPI) SetConnectionSound(request SetConnectionSoundRequest) (*agent.SetConnectionSoundOutput, error) {
	return respond(a.access, func(ctx context.Context) (*agent.SetConnectionSoundOutput, apperrors.ApplicationError) {
		return a.usecases.SetConnectionSound.Execute(ctx, agent.SetConnectionSoundInput{Enabled: request.Enabled})
	})
}

func (a *AgentAPI) SetProposalSound(request SetProposalSoundRequest) (*agent.SetProposalSoundOutput, error) {
	return respond(a.access, func(ctx context.Context) (*agent.SetProposalSoundOutput, apperrors.ApplicationError) {
		return a.usecases.SetProposalSound.Execute(ctx, agent.SetProposalSoundInput{Enabled: request.Enabled})
	})
}

func (a *AgentAPI) Reject(request RejectProposalRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*agent.RejectOutput, apperrors.ApplicationError) {
		return a.usecases.Reject.Execute(ctx, agent.RejectInput{ProposalID: request.ID})
	})
	return err
}

func (a *AgentAPI) PlayConnectionSound() error { return a.playSound(false) }

func (a *AgentAPI) PlayProposalSound() error { return a.playSound(true) }

func (a *AgentAPI) playSound(proposal bool) error {
	_, err := respond(a.access, func(ctx context.Context) (*agent.PlaySoundOutput, apperrors.ApplicationError) {
		return a.usecases.PlaySound.Execute(ctx, agent.PlaySoundInput{Proposal: proposal})
	})
	return err
}

func (a *AgentAPI) start(ctx context.Context) {
	a.bridge.SetSounds(chime.New())
	a.bridge.SetLibraryListener(func() { runtime.EventsEmit(ctx, "library:changed") })
	a.bridge.SetListener(func(state bridge.State) { runtime.EventsEmit(ctx, "agent:state", agent.ToStateOutputData(state)) })
	runtime.EventsEmit(ctx, "agent:state", agent.ToStateOutputData(a.bridge.Get()))
}

func (a *AgentAPI) restoreSaved() {
	_, _ = respond(a.access, func(ctx context.Context) (*agent.RestoreSavedOutput, apperrors.ApplicationError) {
		return a.usecases.RestoreSaved.Execute(ctx, agent.RestoreSavedInput{})
	})
}

func (a *AgentAPI) shutdown() {
	if a.socket != nil {
		a.socket.Stop()
		a.bridge.Close()
	}
}
