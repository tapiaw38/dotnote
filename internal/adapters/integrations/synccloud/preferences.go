package synccloud

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"dotnote/internal/adapters/integrations/cloudaccount"
)

func (c *HTTPClient) GetPreferences(ctx context.Context) (bool, error) {
	var out struct {
		Data struct {
			CompressImages *bool `json:"compress_images"`
		} `json:"data"`
	}
	if err := c.callOptional(ctx, http.MethodGet, "/sync/preferences", nil, &out); err != nil {
		return true, err
	}
	if out.Data.CompressImages == nil {
		return true, nil
	}
	return *out.Data.CompressImages, nil
}

func (c *HTTPClient) PutPreferences(ctx context.Context, enabled bool) (bool, error) {
	var out struct {
		Data struct {
			CompressImages *bool `json:"compress_images"`
		} `json:"data"`
	}
	body := map[string]bool{"compress_images": enabled}
	if err := c.callOptional(ctx, http.MethodPut, "/sync/preferences", body, &out); err != nil {
		return enabled, err
	}
	if out.Data.CompressImages == nil {
		return enabled, nil
	}
	return *out.Data.CompressImages, nil
}

func (c *HTTPClient) callOptional(ctx context.Context, method, path string, payload, output any) error {
	return c.callRoute(ctx, method, path, payload, output, true)
}

func (c *HTTPClient) callRoute(ctx context.Context, method, path string, payload, output any, optional bool) error {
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
	if optional && status == http.StatusNotFound {
		return ErrUnavailable
	}
	if status < 200 || status >= 300 {
		return mapStatus(status, raw)
	}
	if output != nil && json.Unmarshal(raw, output) != nil {
		return ErrTemporary
	}
	return nil
}
