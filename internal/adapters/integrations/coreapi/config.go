package coreapi

import (
	"context"
	"net/http"

	"dotnote/internal/domain"
)

func (c *client) Config(ctx context.Context, baseURL string) (domain.CloudEndpoints, string, error) {
	var payload struct {
		Data struct {
			AuthURL string `json:"auth_url"`
			LinkURL string `json:"link_url"`
		} `json:"data"`
	}
	if err := c.call(ctx, http.MethodGet, baseURL+"/config", "", nil, &payload); err != nil {
		return domain.CloudEndpoints{}, "", err
	}
	endpoints := domain.CloudEndpoints{AuthURL: payload.Data.AuthURL, CoreURL: baseURL}.Normalized()
	if !domain.ValidServiceURL(endpoints.AuthURL) || !domain.ValidServiceURL(payload.Data.LinkURL) {
		return domain.CloudEndpoints{}, "", ErrInvalid
	}
	return endpoints, payload.Data.LinkURL, nil
}
