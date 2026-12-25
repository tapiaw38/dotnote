package publish

import "dotnote/internal/platform/appcontext"

type Usecases struct {
	GetState   GetStateUsecase
	Connect    ConnectUsecase
	Disconnect DisconnectUsecase
	Publish    PublishUsecase
	Unpublish  UnpublishUsecase
}

func NewUsecases(contextFactory appcontext.Factory) Usecases {
	return Usecases{
		GetState:   NewGetStateUsecase(contextFactory),
		Connect:    NewConnectUsecase(contextFactory),
		Disconnect: NewDisconnectUsecase(contextFactory),
		Publish:    NewPublishUsecase(contextFactory),
		Unpublish:  NewUnpublishUsecase(contextFactory),
	}
}
