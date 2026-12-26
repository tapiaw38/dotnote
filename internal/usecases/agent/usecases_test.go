package agent_test

import (
	"context"
	"errors"
	"testing"

	"dotnote/internal/adapters/integrations"
	socketMocks "dotnote/internal/adapters/integrations/agentsocket/mocks"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/unixsocket"
	"dotnote/internal/usecases/agent"
	"dotnote/internal/usecases/agent/bridge"
	"dotnote/internal/usecases/agent/bridge/mocks"
	"dotnote/internal/usecases/foldersync/engine"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestUsecases_Errors(t *testing.T) {
	ctx := context.Background()
	failure := errors.New("failed")
	tests := map[string]struct {
		prepare func(*mocks.MockEngine, *socketMocks.MockSocket)
		execute func(agent.Usecases) apperrors.ApplicationError
		code    string
	}{
		"configure suspends the bridge when the socket is taken": {
			prepare: func(e *mocks.MockEngine, s *socketMocks.MockSocket) {
				e.EXPECT().Configure(true, []string{"b"}, false, nil, false).Return(bridge.State{}, nil)
				s.EXPECT().Start().Return(unixsocket.ErrListening)
				e.EXPECT().Suspend()
				e.EXPECT().Emit()
			},
			execute: func(u agent.Usecases) apperrors.ApplicationError {
				_, err := u.Configure.Execute(ctx, agent.ConfigureInput{Enabled: true, Books: []string{"b"}})
				return err
			},
			code: "agent:socket-listening:conflict",
		},
		"restore suspends the bridge when the socket is taken": {
			prepare: func(e *mocks.MockEngine, s *socketMocks.MockSocket) {
				e.EXPECT().RestoreSaved().Return(bridge.State{Enabled: true}, nil)
				s.EXPECT().Start().Return(unixsocket.ErrListening)
				e.EXPECT().Suspend()
				e.EXPECT().Emit()
			},
			execute: func(u agent.Usecases) apperrors.ApplicationError {
				_, err := u.RestoreSaved.Execute(ctx, agent.RestoreSavedInput{})
				return err
			},
			code: "agent:socket-listening:conflict",
		},
		"restore saved": {
			prepare: func(e *mocks.MockEngine, _ *socketMocks.MockSocket) {
				e.EXPECT().RestoreSaved().Return(bridge.State{}, failure)
			},
			execute: func(u agent.Usecases) apperrors.ApplicationError {
				_, err := u.RestoreSaved.Execute(ctx, agent.RestoreSavedInput{})
				return err
			},
			code: "agent:request:internal",
		},
		"review": {
			prepare: func(e *mocks.MockEngine, _ *socketMocks.MockSocket) {
				e.EXPECT().Review("p").Return(bridge.Proposal{}, failure)
			},
			execute: func(u agent.Usecases) apperrors.ApplicationError {
				_, err := u.Review.Execute(ctx, agent.ReviewInput{ProposalID: "p"})
				return err
			},
			code: "agent:request:internal",
		},
		"claim": {
			prepare: func(e *mocks.MockEngine, _ *socketMocks.MockSocket) {
				e.EXPECT().Claim("p").Return(bridge.Proposal{}, failure)
			},
			execute: func(u agent.Usecases) apperrors.ApplicationError {
				_, err := u.Claim.Execute(ctx, agent.ClaimInput{ProposalID: "p"})
				return err
			},
			code: "agent:request:internal",
		},
		"approve": {
			prepare: func(e *mocks.MockEngine, _ *socketMocks.MockSocket) {
				e.EXPECT().Approve("p").Return(engine.LinkResult{}, failure)
				e.EXPECT().Emit()
			},
			execute: func(u agent.Usecases) apperrors.ApplicationError {
				_, err := u.Approve.Execute(ctx, agent.ApproveInput{ProposalID: "p"})
				return err
			},
			code: "agent:request:internal",
		},
		"connection sound": {
			prepare: func(e *mocks.MockEngine, _ *socketMocks.MockSocket) {
				e.EXPECT().MuteConnectionSound(true).Return(bridge.State{}, failure)
				e.EXPECT().Emit()
			},
			execute: func(u agent.Usecases) apperrors.ApplicationError {
				_, err := u.SetConnectionSound.Execute(ctx, agent.SetConnectionSoundInput{})
				return err
			},
			code: "agent:request:internal",
		},
		"proposal sound": {
			prepare: func(e *mocks.MockEngine, _ *socketMocks.MockSocket) {
				e.EXPECT().MuteProposalSound(false).Return(bridge.State{}, failure)
				e.EXPECT().Emit()
			},
			execute: func(u agent.Usecases) apperrors.ApplicationError {
				_, err := u.SetProposalSound.Execute(ctx, agent.SetProposalSoundInput{Enabled: true})
				return err
			},
			code: "agent:request:internal",
		},
		"finish": {
			prepare: func(e *mocks.MockEngine, _ *socketMocks.MockSocket) {
				e.EXPECT().Finish("p", "accepted", "n").Return(failure)
				e.EXPECT().Emit()
			},
			execute: func(u agent.Usecases) apperrors.ApplicationError {
				_, err := u.Finish.Execute(ctx, agent.FinishInput{ProposalID: "p", Outcome: "accepted", NoteID: "n"})
				return err
			},
			code: "agent:request:internal",
		},
		"call tool": {
			prepare: func(e *mocks.MockEngine, _ *socketMocks.MockSocket) {
				e.EXPECT().Dispatch("s", "read_note", gomock.Any()).Return(nil, failure)
			},
			execute: func(u agent.Usecases) apperrors.ApplicationError {
				_, err := u.CallTool.Execute(ctx, agent.CallToolInput{SessionID: "s", Tool: "read_note"})
				return err
			},
			code: "agent:request:internal",
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			bridgeEngine, socket := mocks.NewMockEngine(ctrl), socketMocks.NewMockSocket(ctrl)
			tc.prepare(bridgeEngine, socket)
			factory := appcontext.NewFactory(nil, &integrations.Integrations{AgentSocket: socket}, appcontext.Config{}, appcontext.WithAgent(bridgeEngine))

			err := tc.execute(agent.NewUsecases(factory))

			if assert.NotNil(t, err) {
				assert.Equal(t, tc.code, err.Code())
			}
		})
	}
}

func TestUsecases_SessionsAndSounds(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	bridgeEngine := mocks.NewMockEngine(ctrl)
	bridgeEngine.EXPECT().Get().Return(bridge.State{Writes: true})
	bridgeEngine.EXPECT().NewSession().Return("s")
	bridgeEngine.EXPECT().DropSession("s")
	bridgeEngine.EXPECT().Emit()
	bridgeEngine.EXPECT().PreviewSound(true)
	usecases := agent.NewUsecases(appcontext.NewFactory(nil, nil, appcontext.Config{}, appcontext.WithAgent(bridgeEngine)))

	state, err := usecases.GetState.Execute(ctx, agent.GetStateInput{})
	assert.Nil(t, err)
	assert.True(t, state.Data.Writes)
	opened, err := usecases.OpenSession.Execute(ctx, agent.OpenSessionInput{})
	assert.Nil(t, err)
	_, err = usecases.CloseSession.Execute(ctx, agent.CloseSessionInput{SessionID: opened.Data})
	assert.Nil(t, err)
	_, err = usecases.PlaySound.Execute(ctx, agent.PlaySoundInput{Proposal: true})
	assert.Nil(t, err)
}
