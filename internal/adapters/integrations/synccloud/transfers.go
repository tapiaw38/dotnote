package synccloud

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"dotnote/internal/domain"
)

const maxObjectBytes = 32 << 20

type signedTransfer struct {
	ObjectID string            `json:"object_id"`
	URL      string            `json:"url"`
	Method   string            `json:"method"`
	Headers  map[string]string `json:"headers"`
}

type uploadItem struct {
	ObjectID  string `json:"object_id"`
	SizeBytes int64  `json:"size_bytes"`
}

func (c *HTTPClient) requestUploads(ctx context.Context, libraryID string, objects []Object) ([]signedTransfer, error) {
	items := make([]uploadItem, len(objects))
	for i, object := range objects {
		items[i] = uploadItem{object.ID, int64(len(object.Data))}
	}
	var result struct {
		Data struct {
			Uploads []signedTransfer `json:"uploads"`
		} `json:"data"`
	}
	body := struct {
		LibraryID string       `json:"library_id"`
		Objects   []uploadItem `json:"objects"`
	}{libraryID, items}
	if err := c.call(ctx, http.MethodPost, "/sync/uploads", body, &result); err != nil {
		return nil, err
	}
	return result.Data.Uploads, nil
}

func (c *HTTPClient) requestDownloads(ctx context.Context, libraryID string, ids []string) ([]signedTransfer, error) {
	var result struct {
		Data struct {
			Downloads []signedTransfer `json:"downloads"`
		} `json:"data"`
	}
	body := struct {
		LibraryID string   `json:"library_id"`
		ObjectIDs []string `json:"object_ids"`
	}{libraryID, ids}
	if err := c.call(ctx, http.MethodPost, "/sync/downloads", body, &result); err != nil {
		return nil, err
	}
	return result.Data.Downloads, nil
}

func transferMap(signed []signedTransfer, ids []string, method string) (map[string]signedTransfer, error) {
	if len(signed) != len(ids) {
		return nil, ErrObjectInvalid
	}
	allowed := make(map[string]bool, len(ids))
	for _, id := range ids {
		if allowed[id] {
			return nil, ErrObjectInvalid
		}
		allowed[id] = true
	}
	out := make(map[string]signedTransfer, len(signed))
	for _, item := range signed {
		if !allowed[item.ObjectID] || item.Method != method || !domain.ValidTransferURL(item.URL) {
			return nil, ErrObjectInvalid
		}
		if _, exists := out[item.ObjectID]; exists {
			return nil, ErrObjectInvalid
		}
		out[item.ObjectID] = item
	}
	return out, nil
}

func (c *HTTPClient) transfer(ctx context.Context, signed signedTransfer, data []byte) ([]byte, bool, error) {
	size := len(data)
	if signed.Method == http.MethodGet {
		size = maxObjectBytes
	}
	timeout := max(60*time.Second, time.Duration((size+32767)/32768)*time.Second)
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var body io.Reader
	if signed.Method == http.MethodPut {
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, signed.Method, signed.URL, body)
	if err != nil {
		return nil, false, ErrObjectInvalid
	}
	for name, value := range signed.Headers {
		if strings.EqualFold(name, "authorization") || strings.EqualFold(name, "cookie") || strings.EqualFold(name, "host") {
			return nil, false, ErrObjectInvalid
		}
		req.Header.Set(name, value)
	}
	if signed.Method == http.MethodPut {
		req.ContentLength = int64(len(data))
	}
	resp, err := c.transferHTTP.Do(req)
	if err != nil {
		return nil, false, ErrTemporary
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized {
		return nil, true, ErrTemporary
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, false, ErrTemporary
	}
	if signed.Method == http.MethodPut {
		return nil, false, nil
	}
	if resp.ContentLength < 0 || resp.ContentLength > maxObjectBytes {
		return nil, false, ErrObjectInvalid
	}
	out, err := io.ReadAll(io.LimitReader(resp.Body, maxObjectBytes+1))
	if err != nil || int64(len(out)) != resp.ContentLength || len(out) > maxObjectBytes {
		return nil, false, ErrObjectInvalid
	}
	return out, false, nil
}

func parallel(ctx context.Context, count int, fn func(int) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var wg sync.WaitGroup
	var once sync.Once
	var first error
	sem := make(chan struct{}, 4)
	for i := 0; i < count; i++ {
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			wg.Wait()
			if first != nil {
				return first
			}
			return ErrTemporary
		}
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			if err := fn(i); err != nil {
				once.Do(func() { first = err; cancel() })
			}
		}(i)
	}
	wg.Wait()
	return first
}
