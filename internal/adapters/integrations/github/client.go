package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

//go:generate mockgen -source=client.go -destination=mocks/client_mock.go -package=mocks

const (
	DefaultBaseURL   = "https://api.github.com"
	maxResponseBytes = 1 << 20
	maxMessageLength = 200
)

var (
	ErrUnreachable = errors.New("github unreachable")
	ErrUnreadable  = errors.New("github response unreadable")
)

type (
	APIError struct {
		Status  int
		Message string
	}

	Gist struct {
		Description string
		Files       map[string]string
	}

	GistResult struct {
		ID      string
		HTMLURL string
		RawURLs map[string]string
	}

	Client interface {
		CreateGist(ctx context.Context, token string, gist Gist) (GistResult, error)
		UpdateGist(ctx context.Context, token, id string, gist Gist) (GistResult, error)
		DeleteGist(ctx context.Context, token, id string) error
	}

	client struct {
		http    *http.Client
		baseURL string
	}

	gistFile struct {
		Content string `json:"content"`
	}

	gistRequest struct {
		Description string              `json:"description"`
		Public      bool                `json:"public"`
		Files       map[string]gistFile `json:"files"`
	}

	gistResponse struct {
		ID      string `json:"id"`
		HTMLURL string `json:"html_url"`
		Files   map[string]struct {
			RawURL string `json:"raw_url"`
		} `json:"files"`
		Message string `json:"message"`
	}
)

func (e *APIError) Error() string { return "GitHub publishing failed: " + e.Message }

func NewClient(base *http.Client, baseURL string) Client {
	if base == nil {
		base = &http.Client{Timeout: 20 * time.Second}
	}
	safe := *base
	safe.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	if strings.TrimSpace(baseURL) == "" {
		baseURL = DefaultBaseURL
	}
	return &client{http: &safe, baseURL: strings.TrimRight(baseURL, "/")}
}

func (c *client) CreateGist(ctx context.Context, token string, gist Gist) (GistResult, error) {
	return c.request(ctx, http.MethodPost, "/gists", token, toRequest(gist))
}

func (c *client) UpdateGist(ctx context.Context, token, id string, gist Gist) (GistResult, error) {
	return c.request(ctx, http.MethodPatch, "/gists/"+url.PathEscape(id), token, toRequest(gist))
}

func (c *client) DeleteGist(ctx context.Context, token, id string) error {
	_, err := c.request(ctx, http.MethodDelete, "/gists/"+url.PathEscape(id), token, nil)
	return err
}

func toRequest(gist Gist) *gistRequest {
	files := make(map[string]gistFile, len(gist.Files))
	for name, content := range gist.Files {
		files[name] = gistFile{Content: content}
	}
	return &gistRequest{Description: gist.Description, Files: files}
}

func (c *client) newRequest(ctx context.Context, method, path, token string, payload *gistRequest) (*http.Request, error) {
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	request.Header.Set("User-Agent", "Dotnote")
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	return request, nil
}

func (c *client) request(ctx context.Context, method, path, token string, payload *gistRequest) (GistResult, error) {
	request, err := c.newRequest(ctx, method, path, token, payload)
	if err != nil {
		return GistResult{}, err
	}
	response, err := c.http.Do(request)
	if err != nil {
		return GistResult{}, ErrUnreachable
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes))
	if err != nil {
		return GistResult{}, ErrUnreadable
	}
	var parsed gistResponse
	_ = json.Unmarshal(data, &parsed)
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return GistResult{}, apiError(response.StatusCode, parsed.Message)
	}
	return toResult(parsed), nil
}

func apiError(status int, message string) error {
	message = strings.TrimSpace(message)
	if message == "" {
		message = http.StatusText(status)
	}
	return &APIError{Status: status, Message: message[:min(len(message), maxMessageLength)]}
}

func toResult(response gistResponse) GistResult {
	result := GistResult{ID: response.ID, HTMLURL: response.HTMLURL}
	if response.Files != nil {
		result.RawURLs = make(map[string]string, len(response.Files))
		for name, file := range response.Files {
			result.RawURLs[name] = file.RawURL
		}
	}
	return result
}

func IsNotFound(err error) bool {
	var apiError *APIError
	return errors.As(err, &apiError) && apiError.Status == http.StatusNotFound
}
