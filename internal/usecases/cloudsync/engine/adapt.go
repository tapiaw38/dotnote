package engine

import (
	"context"
	"errors"

	"dotnote/internal/adapters/integrations/synccloud"
)

type cloudClient struct{ inner synccloud.Client }

func AdaptClient(inner synccloud.Client) Client { return cloudClient{inner: inner} }

func (c cloudClient) GetLibrary(ctx context.Context) (*RemoteLibrary, error) {
	remote, err := c.inner.GetLibrary(ctx)
	if err != nil || remote == nil {
		return nil, mapCloud(err)
	}
	return &RemoteLibrary{LibraryID: remote.LibraryID, KeyID: remote.KeyID, RecoverySalt: remote.RecoverySalt, WrappedKey: remote.WrappedKey, LastSeq: remote.LastSeq, CompressImages: remote.CompressImages}, nil
}

func (c cloudClient) CreateLibrary(ctx context.Context, lib RemoteLibrary) (*RemoteLibrary, error) {
	created, err := c.inner.CreateLibrary(ctx, synccloud.Library{LibraryID: lib.LibraryID, KeyID: lib.KeyID, RecoverySalt: lib.RecoverySalt, WrappedKey: lib.WrappedKey})
	if err != nil {
		return nil, mapCloud(err)
	}
	return &RemoteLibrary{LibraryID: created.LibraryID, KeyID: created.KeyID, RecoverySalt: created.RecoverySalt, WrappedKey: created.WrappedKey, LastSeq: created.LastSeq}, nil
}

func (c cloudClient) DeleteLibrary(ctx context.Context, libraryID string) error {
	return mapCloud(c.inner.DeleteLibrary(ctx, libraryID))
}

func (c cloudClient) Upload(ctx context.Context, libraryID string, objects []Object) error {
	items := make([]synccloud.Object, len(objects))
	for i, object := range objects {
		items[i] = synccloud.Object{ID: object.ID, Data: object.Data}
	}
	return mapCloud(c.inner.Upload(ctx, libraryID, items))
}

func (c cloudClient) Commit(ctx context.Context, libraryID string, changes []Change) ([]Result, error) {
	items := make([]synccloud.Change, len(changes))
	for i, change := range changes {
		items[i] = synccloud.Change{EntityID: change.EntityID, BaseRevision: change.BaseRevision, ObjectID: change.ObjectID, Deleted: change.Deleted}
	}
	results, err := c.inner.Commit(ctx, libraryID, items)
	if err != nil {
		return nil, mapCloud(err)
	}
	out := make([]Result, len(results))
	for i, result := range results {
		out[i] = Result{EntityID: result.EntityID, Status: result.Status, Revision: result.Revision, Seq: result.Seq, ObjectID: result.ObjectID, Deleted: result.Deleted}
	}
	return out, nil
}

func (c cloudClient) Changes(ctx context.Context, libraryID string, after int64) (ChangesPage, error) {
	page, err := c.inner.Changes(ctx, libraryID, after)
	if err != nil {
		return ChangesPage{}, mapCloud(err)
	}
	out := ChangesPage{Next: page.Next, HasMore: page.HasMore}
	for _, change := range page.Changes {
		out.Changes = append(out.Changes, RemoteChange{EntityID: change.EntityID, Revision: change.Revision, Seq: change.Seq, ObjectID: change.ObjectID, Deleted: change.Deleted})
	}
	return out, nil
}

func (c cloudClient) Download(ctx context.Context, libraryID string, ids []string) ([]Object, error) {
	objects, err := c.inner.Download(ctx, libraryID, ids)
	if err != nil {
		return nil, mapCloud(err)
	}
	out := make([]Object, len(objects))
	for i, object := range objects {
		out[i] = Object{ID: object.ID, Data: object.Data}
	}
	return out, nil
}

func mapCloud(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, synccloud.ErrTemporary):
		return ErrTemporary
	case errors.Is(err, synccloud.ErrSession):
		return ErrSession
	case errors.Is(err, synccloud.ErrPlan):
		return ErrPlan
	case errors.Is(err, synccloud.ErrFreeEnded):
		return ErrFreeEnded
	case errors.Is(err, synccloud.ErrQuota):
		return ErrQuota
	case errors.Is(err, synccloud.ErrLibraryMismatch):
		return ErrLibraryMismatch
	case errors.Is(err, synccloud.ErrLibraryMissing):
		return ErrLibraryMissing
	case errors.Is(err, synccloud.ErrObjectMissing):
		return ErrObjectMissing
	case errors.Is(err, synccloud.ErrLibraryExists):
		return ErrLibraryExists
	case errors.Is(err, synccloud.ErrObjectInvalid):
		return ErrObjectInvalid
	case errors.Is(err, synccloud.ErrKeyring):
		return ErrKeyring
	case errors.Is(err, synccloud.ErrUnavailable):
		return ErrUnavailable
	default:
		return err
	}
}
