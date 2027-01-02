package mobile_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"dotnote/internal/adapters/integrations/synccloud"
	"github.com/stretchr/testify/require"
)

func coreEntity(t *testing.T, endpoint, libraryID, entity string) (synccloud.RemoteChange, bool) {
	t.Helper()
	var latest synccloud.RemoteChange
	var found bool
	var after int64
	for {
		query := url.Values{"library_id": {libraryID}, "after": {strconv.FormatInt(after, 10)}}
		request, err := http.NewRequest(http.MethodGet, endpoint+"/sync/changes?"+query.Encode(), nil)
		require.NoError(t, err)
		request.Header.Set("Authorization", "Bearer "+localToken(t))
		response, err := http.DefaultClient.Do(request)
		require.NoError(t, err)
		var envelope struct {
			Data synccloud.ChangesPage `json:"data"`
		}
		require.Equal(t, http.StatusOK, response.StatusCode)
		require.NoError(t, json.NewDecoder(response.Body).Decode(&envelope))
		require.NoError(t, response.Body.Close())
		for _, change := range envelope.Data.Changes {
			if change.EntityID == entity && (!found || change.Revision > latest.Revision) {
				latest, found = change, true
			}
		}
		if !envelope.Data.HasMore {
			return latest, found
		}
		require.Greater(t, envelope.Data.Next, after)
		after = envelope.Data.Next
	}
}

func coreUsage(t *testing.T, endpoint string) int64 {
	t.Helper()
	request, err := http.NewRequest(http.MethodGet, endpoint+"/profile/account", nil)
	require.NoError(t, err)
	request.Header.Set("Authorization", "Bearer "+localToken(t))
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer response.Body.Close()
	require.Equal(t, http.StatusOK, response.StatusCode)
	var data struct {
		Data struct {
			Storage struct {
				Used int64 `json:"used_bytes"`
			} `json:"storage"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&data))
	return data.Data.Storage.Used
}
