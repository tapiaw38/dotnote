package synccloud

import (
	"context"
	"net/http"
)

func (c *HTTPClient) Upload(ctx context.Context, libraryID string, objects []Object) error {
	for offset := 0; offset < len(objects); offset += 100 {
		batch := objects[offset:min(offset+100, len(objects))]
		ids := make([]string, len(batch))
		for i, item := range batch {
			if len(item.Data) > maxObjectBytes {
				return ErrObjectInvalid
			}
			ids[i] = item.ID
		}
		urls, err := c.requestUploads(ctx, libraryID, batch)
		if err != nil {
			return err
		}
		index, err := transferMap(urls, ids, http.MethodPut)
		if err != nil {
			return err
		}
		err = parallel(ctx, len(batch), func(i int) error {
			item := batch[i]
			_, expired, err := c.transfer(ctx, index[item.ID], item.Data)
			if !expired {
				return err
			}
			fresh, err := c.requestUploads(ctx, libraryID, []Object{item})
			if err != nil {
				return err
			}
			indexed, err := transferMap(fresh, []string{item.ID}, http.MethodPut)
			if err != nil {
				return err
			}
			_, _, err = c.transfer(ctx, indexed[item.ID], item.Data)
			return err
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (c *HTTPClient) Download(ctx context.Context, libraryID string, ids []string) ([]Object, error) {
	out := make([]Object, len(ids))
	for offset := 0; offset < len(ids); offset += 100 {
		batch := ids[offset:min(offset+100, len(ids))]
		urls, err := c.requestDownloads(ctx, libraryID, batch)
		if err != nil {
			return nil, err
		}
		index, err := transferMap(urls, batch, http.MethodGet)
		if err != nil {
			return nil, err
		}
		base := offset
		err = parallel(ctx, len(batch), func(i int) error {
			id := batch[i]
			data, expired, err := c.transfer(ctx, index[id], nil)
			if expired {
				fresh, e := c.requestDownloads(ctx, libraryID, []string{id})
				if e != nil {
					return e
				}
				indexed, e := transferMap(fresh, []string{id}, http.MethodGet)
				if e != nil {
					return e
				}
				data, _, err = c.transfer(ctx, indexed[id], nil)
			}
			if err != nil {
				return err
			}
			out[base+i] = Object{ID: id, Data: data}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

var _ Client = (*HTTPClient)(nil)
