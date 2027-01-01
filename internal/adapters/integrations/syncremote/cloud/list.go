package cloud

import (
	"context"
	"encoding/xml"
	"strings"

	"dotnote/internal/adapters/integrations/coreapi"
	"dotnote/internal/adapters/integrations/syncremote"
)

type listBucket struct {
	IsTruncated bool `xml:"IsTruncated"`
	Contents    []struct {
		Key  string `xml:"Key"`
		Size int64  `xml:"Size"`
	} `xml:"Contents"`
}

func (s *Store) listObjects(ctx context.Context, signed coreapi.Presign, prefix string) ([]syncremote.Object, error) {
	var body []byte
	if err := s.transfer(ctx, signed, nil, &body); err != nil {
		return nil, err
	}
	var page listBucket
	if xml.Unmarshal(body, &page) != nil || page.IsTruncated {
		return nil, ErrUnreachable
	}
	owner := strings.TrimSuffix(signed.ObjectKey, prefix)
	objects := make([]syncremote.Object, 0, len(page.Contents))
	for _, item := range page.Contents {
		key := item.Key
		if owner != "" {
			key = strings.TrimPrefix(key, owner)
		}
		objects = append(objects, syncremote.Object{Key: key, Size: item.Size})
	}
	return objects, nil
}
