package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/platform/synccodec"
)

func (e *Engine) blobLocal(ctx context.Context, id string) (bool, error) {
	if e.files != nil && e.files.Has(id) {
		return true, nil
	}
	stored, found, err := e.aliasTarget(ctx, id)
	if err != nil || !found {
		return false, err
	}
	return e.files != nil && e.files.Has(stored), nil
}

func (e *Engine) aliasTarget(ctx context.Context, id string) (string, bool, error) {
	if e.aliases == nil {
		return "", false, nil
	}
	return e.aliases.AttachmentAlias(ctx, id)
}

func (e *Engine) uploadBytes(ctx context.Context, id string) (string, []byte, bool, error) {
	if e.files.Has(id) {
		data, err := e.files.Read(id)
		if err != nil {
			return "", nil, false, err
		}
		plain, variant, err := e.prepareUpload(id, data)
		return id, plain, variant, err
	}
	stored, found, err := e.aliasTarget(ctx, id)
	if err != nil || !found {
		return "", nil, false, err
	}
	data, err := e.files.Read(stored)
	if err != nil {
		return "", nil, false, err
	}
	plain, err := synccodec.EncodeImageVariant(id, stored, data)
	return id, plain, true, err
}

func (e *Engine) prepareUpload(id string, data []byte) ([]byte, bool, error) {
	if e.shrinker == nil || e.compression == nil || !e.compression.Enabled() {
		plain, err := synccodec.EncodeBlob(id, data)
		return plain, false, err
	}
	shrunk, changed, err := e.shrinker.Shrink(data)
	if err != nil || !changed {
		plain, encErr := synccodec.EncodeBlob(id, data)
		return plain, false, encErr
	}
	ext := attachments.RasterExtension(shrunk)
	if ext == "" {
		plain, encErr := synccodec.EncodeBlob(id, data)
		return plain, false, encErr
	}
	sum := sha256.Sum256(shrunk)
	stored := hex.EncodeToString(sum[:]) + "." + ext
	if stored == id {
		plain, encErr := synccodec.EncodeBlob(id, data)
		return plain, false, encErr
	}
	plain, err := synccodec.EncodeImageVariant(id, stored, shrunk)
	if err != nil {
		fallback, encErr := synccodec.EncodeBlob(id, data)
		return fallback, false, encErr
	}
	return plain, true, nil
}

func (e *Engine) storeDownload(ctx context.Context, id string, content synccodec.BlobContent) error {
	if content.Kind == "blob" {
		if content.ID != id {
			return errSkipBlob
		}
		return e.files.Put(id, content.Data)
	}
	if content.Kind != "image-variant" || content.ID != id {
		return errSkipBlob
	}
	if err := e.files.Put(content.Stored, content.Data); err != nil {
		return err
	}
	if e.aliases == nil {
		return errSkipBlob
	}
	if e.files.Has(id) {
		return nil
	}
	return e.aliases.SaveAttachmentAlias(ctx, id, content.Stored)
}
