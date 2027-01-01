package coreapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

const maxBody = 1 << 20

type presignJSON struct {
	Data struct {
		URL       string            `json:"url"`
		Method    string            `json:"method"`
		ObjectKey string            `json:"object_key"`
		Headers   map[string]string `json:"headers"`
	} `json:"data"`
}

func (c *client) Presign(ctx context.Context, baseURL, token string, input PresignRequest) (Presign, error) {
	var payload presignJSON
	if err := c.call(ctx, http.MethodPost, baseURL+"/sync/presign", token, input, &payload); err != nil {
		return Presign{}, err
	}
	if payload.Data.URL == "" || payload.Data.Method == "" {
		return Presign{}, ErrInvalid
	}
	return Presign{URL: payload.Data.URL, Method: payload.Data.Method, ObjectKey: payload.Data.ObjectKey, Headers: payload.Data.Headers}, nil
}

func (c *client) call(ctx context.Context, method, endpoint, token string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return ErrInvalid
		}
		reader = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return ErrUnreachable
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := c.http.Do(request)
	if err != nil {
		return ErrUnreachable
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, maxBody+1))
	if err != nil || len(data) > maxBody {
		return ErrInvalid
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return statusError(response.StatusCode, data)
	}
	if out == nil || len(data) == 0 {
		return nil
	}
	if json.Unmarshal(data, out) != nil {
		return ErrInvalid
	}
	return nil
}

func statusError(status int, data []byte) error {
	var payload struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(data, &payload)
	switch {
	case strings.HasPrefix(payload.Code, "sync:quota"):
		return ErrQuota
	case payload.Code == "sync:request:invalid":
		return ErrInvalid
	case payload.Code == "sync:access:free-ended":
		return ErrFreeMonthEnded
	case payload.Code == "sync:access:forbidden" || payload.Code == "sync:access:expired":
		return ErrForbidden
	case status == http.StatusUnauthorized:
		return ErrUnauthorized
	case status == http.StatusNotFound:
		return ErrNotFound
	case status == http.StatusConflict:
		return ErrExists
	case status == http.StatusForbidden || status == http.StatusPaymentRequired:
		return ErrForbidden
	}
	return ErrUnreachable
}
