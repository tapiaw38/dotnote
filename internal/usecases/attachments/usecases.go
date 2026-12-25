package attachments

import "dotnote/internal/platform/appcontext"

type Usecases struct {
	AddAttachment  AddAttachmentUsecase
	AttachFile     AttachFileUsecase
	SaveAttachment SaveAttachmentUsecase
}

func NewUsecases(contextFactory appcontext.Factory) Usecases {
	return Usecases{
		AddAttachment:  NewAddAttachmentUsecase(contextFactory),
		AttachFile:     NewAttachFileUsecase(contextFactory),
		SaveAttachment: NewSaveAttachmentUsecase(contextFactory),
	}
}
