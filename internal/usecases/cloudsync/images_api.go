package cloudsync

import (
	"context"
	"errors"

	"dotnote/internal/adapters/integrations/synccloud"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/cloudsync/engine"
)

type preferenceClient interface {
	PutPreferences(context.Context, bool) (bool, error)
}

type unusedClient interface {
	ListUnused(context.Context) (synccloud.UnusedList, error)
	DeleteUnused(context.Context, []synccloud.UnusedRef) (synccloud.UnusedDelete, error)
}

func (s *Service) SetImageCompression(ctx context.Context, enabled bool) error {
	if client, ok := s.client.(preferenceClient); ok {
		value, err := client.PutPreferences(ctx, enabled)
		if err != nil && !errors.Is(err, engine.ErrUnavailable) {
			return err
		}
		if err == nil {
			enabled = value
		}
	}
	if saver, ok := s.store.(interface {
		SaveSyncCompressImages(context.Context, bool) error
	}); ok {
		if err := saver.SaveSyncCompressImages(ctx, enabled); err != nil {
			return err
		}
	}
	s.engine.PublishStatus()
	return nil
}

func (s *Service) ListUnusedImages(ctx context.Context) (UnusedImagesData, error) {
	client, ok := s.client.(unusedClient)
	if !ok {
		return UnusedImagesData{Items: []UnusedImage{}}, nil
	}
	list, err := client.ListUnused(ctx)
	if errors.Is(err, engine.ErrUnavailable) {
		return UnusedImagesData{Items: []UnusedImage{}}, nil
	}
	if err != nil {
		return UnusedImagesData{}, err
	}
	index := s.unusedIndex(ctx)
	items := make([]UnusedImage, 0, len(list.Items))
	for _, item := range list.Items {
		row := UnusedImage{EntityID: item.EntityID, Revision: item.Revision, SizeBytes: item.SizeBytes, Since: item.Since}
		if known, ok := index[item.EntityID]; ok {
			row.AttachmentID = known.id
			row.NoteTitle = known.title
		}
		items = append(items, row)
	}
	return UnusedImagesData{Count: list.Count, Bytes: list.Bytes, Items: items}, nil
}

func (s *Service) DeleteUnusedImages(ctx context.Context, items []UnusedImageRef) (DeleteUnusedData, error) {
	client, ok := s.client.(unusedClient)
	if !ok {
		return DeleteUnusedData{}, nil
	}
	refs := make([]synccloud.UnusedRef, len(items))
	for i, item := range items {
		refs[i] = synccloud.UnusedRef{EntityID: item.EntityID, Revision: item.Revision}
	}
	out, err := client.DeleteUnused(ctx, refs)
	if errors.Is(err, engine.ErrUnavailable) {
		return DeleteUnusedData{}, nil
	}
	if err != nil {
		return DeleteUnusedData{}, err
	}
	return DeleteUnusedData{Deleted: out.Deleted, Skipped: out.Skipped, FreedBytes: out.FreedBytes}, nil
}

type (
	SetSyncImageCompressionUsecase interface {
		Execute(context.Context, SetSyncImageCompressionInput) (*SetSyncImageCompressionOutput, apperrors.ApplicationError)
	}
	setSyncImageCompressionUsecase struct{ service *Service }
	SetSyncImageCompressionInput   struct{ Enabled bool }
	SetSyncImageCompressionOutput  struct {
		Data StatusOutputData `json:"data"`
	}
	ListUnusedImagesUsecase interface {
		Execute(context.Context, ListUnusedImagesInput) (*ListUnusedImagesOutput, apperrors.ApplicationError)
	}
	listUnusedImagesUsecase struct{ service *Service }
	ListUnusedImagesInput   struct{}
	ListUnusedImagesOutput  struct {
		Data UnusedImagesData `json:"data"`
	}
	DeleteUnusedImagesUsecase interface {
		Execute(context.Context, DeleteUnusedImagesInput) (*DeleteUnusedImagesOutput, apperrors.ApplicationError)
	}
	deleteUnusedImagesUsecase struct{ service *Service }
	DeleteUnusedImagesInput   struct {
		Items []UnusedImageRef
	}
	DeleteUnusedImagesOutput struct {
		Data DeleteUnusedData `json:"data"`
	}
)

func NewSetSyncImageCompressionUsecase(service *Service) SetSyncImageCompressionUsecase {
	return &setSyncImageCompressionUsecase{service: service}
}
func NewListUnusedImagesUsecase(service *Service) ListUnusedImagesUsecase {
	return &listUnusedImagesUsecase{service: service}
}
func NewDeleteUnusedImagesUsecase(service *Service) DeleteUnusedImagesUsecase {
	return &deleteUnusedImagesUsecase{service: service}
}

func (u *setSyncImageCompressionUsecase) Execute(ctx context.Context, input SetSyncImageCompressionInput) (*SetSyncImageCompressionOutput, apperrors.ApplicationError) {
	if err := u.service.SetImageCompression(ctx, input.Enabled); err != nil {
		return nil, mapError(err)
	}
	status, err := u.service.Status(ctx)
	if err != nil {
		return nil, apperrors.Wrap(mappings.UnexpectedError, err)
	}
	return &SetSyncImageCompressionOutput{Data: statusData(status)}, nil
}

func (u *listUnusedImagesUsecase) Execute(ctx context.Context, _ ListUnusedImagesInput) (*ListUnusedImagesOutput, apperrors.ApplicationError) {
	data, err := u.service.ListUnusedImages(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	return &ListUnusedImagesOutput{Data: data}, nil
}

func (u *deleteUnusedImagesUsecase) Execute(ctx context.Context, input DeleteUnusedImagesInput) (*DeleteUnusedImagesOutput, apperrors.ApplicationError) {
	data, err := u.service.DeleteUnusedImages(ctx, input.Items)
	if err != nil {
		return nil, mapError(err)
	}
	return &DeleteUnusedImagesOutput{Data: data}, nil
}
