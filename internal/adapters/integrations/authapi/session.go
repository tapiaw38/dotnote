package authapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"

	"dotnote/internal/domain"
)

const maxBody = 1 << 20

func (c *client) StartDevice(ctx context.Context, baseURL, deviceName string) (DeviceStart, error) {
	var payload struct {
		DeviceCode string `json:"device_code"`
		UserCode   string `json:"user_code"`
		ExpiresIn  int    `json:"expires_in"`
		Interval   int    `json:"interval"`
	}
	if err := c.post(ctx, baseURL+"/auth/device/start", "", map[string]string{"device_name": deviceName}, &payload); err != nil {
		return DeviceStart{}, err
	}
	if payload.DeviceCode == "" || payload.UserCode == "" {
		return DeviceStart{}, ErrInvalidResponse
	}
	if payload.Interval < 1 {
		payload.Interval = 5
	}
	return DeviceStart{DeviceCode: payload.DeviceCode, UserCode: payload.UserCode, ExpiresIn: payload.ExpiresIn, Interval: payload.Interval}, nil
}

func (c *client) PollDevice(ctx context.Context, baseURL, deviceCode string) (bool, Tokens, domain.AccountIdentity, error) {
	status, data, err := c.exchange(ctx, http.MethodPost, baseURL+"/auth/device/token", "", map[string]string{"device_code": deviceCode})
	if err != nil {
		return false, Tokens{}, domain.AccountIdentity{}, err
	}
	switch status {
	case http.StatusAccepted:
		return true, Tokens{}, domain.AccountIdentity{}, nil
	case http.StatusOK:
		var payload sessionJSON
		if json.Unmarshal(data, &payload) != nil {
			return false, Tokens{}, domain.AccountIdentity{}, ErrInvalidResponse
		}
		tokens, identity, tokenErr := tokensOf(payload)
		return false, tokens, identity, tokenErr
	case http.StatusGone:
		return false, Tokens{}, domain.AccountIdentity{}, ErrDeviceExpired
	case http.StatusNotFound:
		return false, Tokens{}, domain.AccountIdentity{}, ErrDeviceUnknown
	default:
		return false, Tokens{}, domain.AccountIdentity{}, statusError(status, data)
	}
}

func (c *client) Refresh(ctx context.Context, baseURL, refreshToken string) (Tokens, domain.AccountIdentity, error) {
	var payload sessionJSON
	err := c.post(ctx, baseURL+"/auth/refresh", "", map[string]string{"refresh_token": refreshToken}, &payload)
	if err != nil {
		return Tokens{}, domain.AccountIdentity{}, err
	}
	return tokensOf(payload)
}

func (c *client) Me(ctx context.Context, baseURL, accessToken string) (domain.AccountIdentity, error) {
	var payload struct {
		Data userJSON `json:"data"`
	}
	if err := c.get(ctx, baseURL+"/user/me", accessToken, &payload); err != nil {
		return domain.AccountIdentity{}, err
	}
	if payload.Data.Email == "" && payload.Data.Username == "" && payload.Data.ID == "" {
		return domain.AccountIdentity{}, ErrInvalidResponse
	}
	return payload.Data.identity(), nil
}

func tokensOf(payload sessionJSON) (Tokens, domain.AccountIdentity, error) {
	if payload.Token == "" || payload.RefreshToken == "" {
		return Tokens{}, domain.AccountIdentity{}, ErrInvalidResponse
	}
	return Tokens{Access: payload.Token, Refresh: payload.RefreshToken}, payload.Data.identity(), nil
}

func (c *client) get(ctx context.Context, endpoint, token string, out any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return ErrUnreachable
	}
	request.Header.Set("Authorization", "Bearer "+token)
	return c.do(request, out)
}

func (c *client) post(ctx context.Context, endpoint, token string, body any, out any) error {
	encoded, err := json.Marshal(body)
	if err != nil {
		return ErrInvalidResponse
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(encoded))
	if err != nil {
		return ErrUnreachable
	}
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	return c.do(request, out)
}

func (c *client) do(request *http.Request, out any) error {
	status, data, err := c.send(request)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return statusError(status, data)
	}
	if out == nil {
		return nil
	}
	if json.Unmarshal(data, out) != nil {
		return ErrInvalidResponse
	}
	return nil
}

func (c *client) exchange(ctx context.Context, method, endpoint, token string, body any) (int, []byte, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return 0, nil, ErrInvalidResponse
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(encoded))
	if err != nil {
		return 0, nil, ErrUnreachable
	}
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	return c.send(request)
}

func (c *client) send(request *http.Request) (int, []byte, error) {
	response, err := c.http.Do(request)
	if err != nil {
		return 0, nil, ErrUnreachable
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, maxBody+1))
	if err != nil || len(data) > maxBody {
		return 0, nil, ErrInvalidResponse
	}
	return response.StatusCode, data, nil
}

func statusError(status int, data []byte) error {
	var payload errorJSON
	_ = json.Unmarshal(data, &payload)
	if status == http.StatusUnauthorized {
		return ErrSessionRejected
	}
	return ErrUnreachable
}
