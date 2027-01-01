package aiprovider

import (
	"net/url"
	"regexp"
	"strings"
)

const (
	anthropicID            = "anthropic"
	anthropicEndpoint      = "https://api.anthropic.com/v1/messages"
	anthropicVersion       = "2023-06-01"
	openAIEndpoint         = "https://api.openai.com/v1/responses"
	chatPath               = "/chat/completions"
	rewriteTokens          = 4096
	shortTokens            = 512
	anthropicTestTokens    = 64
	anthropicSuggestTokens = 64
	suggestionTemperature  = 0.2
)

var openAIReasoningModel = regexp.MustCompile(`^(gpt-5|o[0-9])`)

type wireRequest struct {
	endpoint string
	headers  map[string]string
	body     any
}

func build(request Request) wireRequest {
	switch {
	case request.Provider.ID == anthropicID:
		return anthropicRequest(request)
	case request.Provider.Custom || request.Provider.ID == "dotnote" || request.Provider.Auth == "account":
		return chatRequest(request)
	}
	return responsesRequest(request)
}

func anthropicRequest(request Request) wireRequest {
	limit := rewriteTokens
	switch request.Purpose {
	case PurposeTest:
		limit = anthropicTestTokens
	case PurposeSuggestion:
		limit = anthropicSuggestTokens
	}
	return wireRequest{
		endpoint: orDefault(request.Provider.URL, anthropicEndpoint),
		headers:  map[string]string{"content-type": "application/json", "x-api-key": request.Key, "anthropic-version": anthropicVersion},
		body:     withSuggestionSampling(request, map[string]any{"model": request.Provider.Model, "max_tokens": limit, "system": request.System, "messages": []any{map[string]string{"role": "user", "content": request.Prompt}}}),
	}
}

func chatRequest(request Request) wireRequest {
	endpoint := request.Provider.URL
	if parsed, err := url.Parse(endpoint); err == nil && !strings.HasSuffix(parsed.Path, chatPath) {
		endpoint = strings.TrimSuffix(endpoint, "/") + chatPath
	}
	return wireRequest{
		endpoint: endpoint,
		headers:  bearerHeaders(request),
		body:     withSuggestionSampling(request, map[string]any{"model": request.Provider.Model, "max_tokens": openAITokens(request.Purpose), "messages": []any{map[string]string{"role": "system", "content": request.System}, map[string]string{"role": "user", "content": request.Prompt}}}),
	}
}

func responsesRequest(request Request) wireRequest {
	body := withSuggestionSampling(request, map[string]any{"model": request.Provider.Model, "max_output_tokens": openAITokens(request.Purpose), "store": false, "instructions": request.System, "input": request.Prompt})
	if request.Purpose == PurposeSuggestion && openAIReasoningModel.MatchString(request.Provider.Model) {
		body["reasoning"] = map[string]string{"effort": "low"}
	}
	return wireRequest{
		endpoint: orDefault(request.Provider.URL, openAIEndpoint),
		headers:  bearerHeaders(request),
		body:     body,
	}
}

func withSuggestionSampling(request Request, body map[string]any) map[string]any {
	if request.Purpose == PurposeSuggestion && !openAIReasoningModel.MatchString(request.Provider.Model) {
		body["temperature"] = suggestionTemperature
	}
	return body
}

func openAITokens(purpose Purpose) int {
	if purpose == PurposeRewrite {
		return rewriteTokens
	}
	return shortTokens
}

func bearerHeaders(request Request) map[string]string {
	headers := map[string]string{"content-type": "application/json"}
	if request.Provider.Auth == "api-key" {
		headers["api-key"] = request.Key
		return headers
	}
	headers["authorization"] = "Bearer " + request.Key
	return headers
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
