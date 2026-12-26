package agent

import "dotnote/internal/platform/appcontext"

type Usecases struct {
	GetState           GetStateUsecase
	Configure          ConfigureUsecase
	RestoreSaved       RestoreSavedUsecase
	Review             ReviewUsecase
	Accept             AcceptUsecase
	Approve            ApproveUsecase
	SetConnectionSound SetConnectionSoundUsecase
	SetProposalSound   SetProposalSoundUsecase
	PlaySound          PlaySoundUsecase
	Reject             RejectUsecase
	OpenSession        OpenSessionUsecase
	CloseSession       CloseSessionUsecase
	CallTool           CallToolUsecase
}

func NewUsecases(contextFactory appcontext.Factory) Usecases {
	return Usecases{
		GetState:           NewGetStateUsecase(contextFactory),
		Configure:          NewConfigureUsecase(contextFactory),
		RestoreSaved:       NewRestoreSavedUsecase(contextFactory),
		Review:             NewReviewUsecase(contextFactory),
		Accept:             NewAcceptUsecase(contextFactory),
		Approve:            NewApproveUsecase(contextFactory),
		SetConnectionSound: NewSetConnectionSoundUsecase(contextFactory),
		SetProposalSound:   NewSetProposalSoundUsecase(contextFactory),
		PlaySound:          NewPlaySoundUsecase(contextFactory),
		Reject:             NewRejectUsecase(contextFactory),
		OpenSession:        NewOpenSessionUsecase(contextFactory),
		CloseSession:       NewCloseSessionUsecase(contextFactory),
		CallTool:           NewCallToolUsecase(contextFactory),
	}
}
