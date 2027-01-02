package mobile

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCloudSyncImageMethodsAreCallable(t *testing.T) {
	core, _, _ := openCore(t)
	for _, method := range []string{"CloudSyncAPI.SetSyncImageCompression", "CloudSyncAPI.ListUnusedImages", "CloudSyncAPI.DeleteUnusedImages"} {
		response := core.Call(method, "[]")
		require.NotContains(t, response, "mobile:method", method+" "+response)
		require.False(t, strings.Contains(response, "This method is not available."), response)
	}
	status := core.Call("CloudSyncAPI.GetSyncStatus", "[]")
	require.Contains(t, status, "compressImages")
}
