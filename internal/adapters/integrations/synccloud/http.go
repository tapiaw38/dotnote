package synccloud

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"dotnote/internal/adapters/integrations/cloudaccount"
	"dotnote/internal/domain"
)

const maxResponseBytes = 1 << 20

type Session interface {
	AccessToken(context.Context) (string, error)
	Endpoints() domain.CloudEndpoints
}

type HTTPClient struct {
	session      Session
	http         *http.Client
	transferHTTP *http.Client
}

func NewHTTPClient(session Session, base *http.Client) *HTTPClient {
	if base == nil {
		base = &http.Client{Timeout: 30 * time.Second}
	}
	safe := *base
	safe.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	safe.Timeout = 30 * time.Second
	transfer := safe
	transfer.Timeout = 0
	return &HTTPClient{session: session, http: &safe, transferHTTP: &transfer}
}

func (c *HTTPClient) call(ctx context.Context, method, path string, payload, output any) error {
	coreURL := c.session.Endpoints().CoreURL
	token, err := c.session.AccessToken(ctx)
	if err != nil {
		if errors.Is(err, cloudaccount.ErrSignedOut) || errors.Is(err, cloudaccount.ErrSessionEnded) {
			return ErrSession
		}
		return ErrTemporary
	}
	var encoded []byte
	if payload != nil {
		encoded, err = json.Marshal(payload)
		if err != nil {
			return ErrObjectInvalid
		}
	}
	status, raw, err := c.send(ctx, coreURL, method, path, token, encoded, payload != nil)
	if err != nil {
		return err
	}
	if status == http.StatusUnauthorized {
		refresher, ok := c.session.(interface {
			RefreshAccessToken(context.Context, string) (string, error)
		})
		if !ok {
			return ErrSession
		}
		token, err = refresher.RefreshAccessToken(ctx, token)
		if err != nil {
			if errors.Is(err, cloudaccount.ErrSignedOut) || errors.Is(err, cloudaccount.ErrSessionEnded) {
				return ErrSession
			}
			return ErrTemporary
		}
		status, raw, err = c.send(ctx, coreURL, method, path, token, encoded, payload != nil)
		if err != nil {
			return err
		}
	}
	if status < 200 || status >= 300 {
		return mapStatus(status, raw)
	}
	if output != nil && json.Unmarshal(raw, output) != nil {
		return ErrTemporary
	}
	return nil
}

func (c *HTTPClient) send(ctx context.Context, coreURL, method, path, token string, encoded []byte, hasBody bool) (int, []byte, error) {
	var body io.Reader
	if hasBody {
		body = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, coreURL+path, body)
	if err != nil {
		return 0, nil, ErrTemporary
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if hasBody {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, ErrTemporary
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil || len(raw) > maxResponseBytes {
		return 0, nil, ErrTemporary
	}
	return resp.StatusCode, raw, nil
}

func (c *HTTPClient) GetLibrary(ctx context.Context) (*Library, error) {
	var out struct {
		Data Library `json:"data"`
	}
	err := c.call(ctx, http.MethodGet, "/sync/library", nil, &out)
	if errors.Is(err, ErrLibraryMissing) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &out.Data, nil
}

func (c *HTTPClient) CreateLibrary(ctx context.Context, lib Library) (*Library, error) {
	var out struct {
		Data Library `json:"data"`
	}
	if err := c.call(ctx, http.MethodPost, "/sync/library", lib, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

func (c *HTTPClient) DeleteLibrary(ctx context.Context, libraryID string) error {
	err := c.call(ctx, http.MethodDelete, "/sync/library", map[string]string{"library_id": libraryID}, nil)
	if errors.Is(err, ErrLibraryMissing) {
		return nil
	}
	return err
}

func (c *HTTPClient) Changes(ctx context.Context, libraryID string, after int64) (ChangesPage, error) {
	query := url.Values{"library_id": {libraryID}, "after": {strconv.FormatInt(after, 10)}, "limit": {"500"}}
	var out struct {
		Data ChangesPage `json:"data"`
	}
	err := c.call(ctx, http.MethodGet, "/sync/changes?"+query.Encode(), nil, &out)
	return out.Data, err
}

func (c *HTTPClient) Commit(ctx context.Context, libraryID string, changes []Change) ([]Result, error) {
	var results []Result
	for offset := 0; offset < len(changes); offset += 100 {
		end := min(offset+100, len(changes))
		var out struct {
			Data struct {
				Results []Result `json:"results"`
			} `json:"data"`
		}
		body := struct {
			LibraryID string   `json:"library_id"`
			Changes   []Change `json:"changes"`
		}{libraryID, changes[offset:end]}
		if err := c.call(ctx, http.MethodPost, "/sync/commit", body, &out); err != nil {
			return results, err
		}
		results = append(results, out.Data.Results...)
	}
	return results, nil
}
