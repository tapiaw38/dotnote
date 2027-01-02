package synccloud

import (
	"context"
	"net/http"
)

func (c *HTTPClient) ReportUnused(ctx context.Context, libraryID string, items []UnusedItem) (int, error) {
	if items == nil {
		items = []UnusedItem{}
	}
	var out struct {
		Data struct {
			Count int `json:"count"`
		} `json:"data"`
	}
	body := struct {
		LibraryID string       `json:"library_id"`
		Items     []UnusedItem `json:"items"`
	}{libraryID, items}
	if err := c.callOptional(ctx, http.MethodPut, "/sync/unused", body, &out); err != nil {
		return 0, err
	}
	return out.Data.Count, nil
}

func (c *HTTPClient) ListUnused(ctx context.Context) (UnusedList, error) {
	var out struct {
		Data UnusedList `json:"data"`
	}
	if err := c.callOptional(ctx, http.MethodGet, "/sync/unused", nil, &out); err != nil {
		return UnusedList{}, err
	}
	if out.Data.Items == nil {
		out.Data.Items = []UnusedEntry{}
	}
	return out.Data, nil
}

func (c *HTTPClient) DeleteUnused(ctx context.Context, items []UnusedRef) (UnusedDelete, error) {
	var out struct {
		Data UnusedDelete `json:"data"`
	}
	body := struct {
		Items []UnusedRef `json:"items"`
	}{items}
	if err := c.callOptional(ctx, http.MethodPost, "/sync/unused/delete", body, &out); err != nil {
		return UnusedDelete{}, err
	}
	return out.Data, nil
}
