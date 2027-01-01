package aiprovider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
)

const (
	maxResponseBytes = 1 << 20
	maxTextLength    = 32000
	rewriteTimeout   = 30 * time.Second
	suggestTimeout   = 12 * time.Second
)

func (c *client) Complete(ctx context.Context, request Request) (string, error) {
	if _, ok := ctx.Deadline(); !ok {
		limit := rewriteTimeout
		if request.Purpose == PurposeSuggestion {
			limit = suggestTimeout
		}
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, limit)
		defer cancel()
	}
	response, err := c.send(ctx, build(request))
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	c.rememberUsage(response)
	payload, err := readPayload(request, response)
	if err != nil {
		return "", err
	}
	return checkedText(extractText(request, payload))
}

func (c *client) send(ctx context.Context, wire wireRequest) (*http.Response, error) {
	encoded, err := json.Marshal(wire.body)
	if err != nil {
		return nil, ErrUnreachable
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, wire.endpoint, bytes.NewReader(encoded))
	if err != nil {
		return nil, ErrUnreachable
	}
	for name, value := range wire.headers {
		request.Header.Set(name, value)
	}
	response, err := c.http.Do(request)
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return nil, ErrTimeout
	}
	if err != nil {
		return nil, ErrUnreachable
	}
	return response, nil
}

func statusError(status int) error {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrAccessRejected
	case http.StatusTooManyRequests:
		return ErrRateLimited
	case http.StatusBadRequest, http.StatusNotFound:
		return ErrModelRejected
	}
	return &StatusError{Status: status}
}

func readPayload(request Request, response *http.Response) (map[string]any, error) {
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil || len(data) > maxResponseBytes {
		return nil, ErrOversized
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, responseError(request, response.StatusCode, data)
	}
	var payload map[string]any
	if json.Unmarshal(data, &payload) != nil {
		return nil, ErrInvalidResponse
	}
	return payload, nil
}

func checkedText(text string) (string, error) {
	switch {
	case text == "":
		return "", ErrNoText
	case len(text) > maxTextLength:
		return "", ErrTextTooLarge
	}
	return text, nil
}

func extractText(request Request, payload map[string]any) string {
	switch {
	case request.Provider.ID == anthropicID:
		return joinText(list(payload["content"]), "text")
	case request.Provider.Custom || request.Provider.ID == "dotnote" || request.Provider.Auth == "account":
		choices := list(payload["choices"])
		if len(choices) == 0 {
			return ""
		}
		return text(object(object(choices[0])["message"])["content"])
	}
	result := ""
	for _, output := range list(payload["output"]) {
		result += joinText(list(object(output)["content"]), "output_text")
	}
	return result
}

func joinText(parts []any, kind string) string {
	result := ""
	for _, part := range parts {
		if object(part)["type"] == kind {
			result += text(object(part)["text"])
		}
	}
	return result
}

func list(value any) []any {
	items, _ := value.([]any)
	return items
}

func object(value any) map[string]any {
	fields, _ := value.(map[string]any)
	return fields
}

func text(value any) string {
	result, _ := value.(string)
	return result
}
