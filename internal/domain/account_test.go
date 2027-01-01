package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCloudEndpointsAndRemoteKeys(t *testing.T) {
	tests := map[string]struct {
		endpoints CloudEndpoints
		valid     bool
	}{
		"https":         {CloudEndpoints{AuthURL: "https://auth.example", CoreURL: "https://core.example/"}, true},
		"core only":     {CloudEndpoints{CoreURL: "http://127.0.0.1:18080"}, true},
		"loopback http": {CloudEndpoints{AuthURL: "http://127.0.0.1:8080", CoreURL: "http://localhost:8081"}, true},
		"public http":   {CloudEndpoints{AuthURL: "http://auth.example", CoreURL: "https://core.example"}, false},
		"missing host":  {CloudEndpoints{CoreURL: "https://"}, false},
		"credentials":   {CloudEndpoints{AuthURL: "https://user:pass@auth.example", CoreURL: "https://core.example"}, false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.valid, tc.endpoints.Valid())
		})
	}
	assert.True(t, ValidTransferURL("https://storage.example/v1/format.json?X-Amz-Signature=abc"))
	assert.True(t, ValidTransferURL("http://127.0.0.1:9/list?list=1"))
	assert.False(t, ValidTransferURL("http://storage.example/v1/format.json?sig=1"))
	assert.True(t, ValidRemoteKey("v1/format.json"))
	assert.False(t, ValidRemoteKey("v1/../secret"))
	assert.False(t, ValidRemoteKey("/v1/format.json"))
	assert.Equal(t, int64(4), AccountStorage{QuotaBytes: 10, UsedBytes: 6}.AvailableBytes())
	assert.True(t, CloudAccount{Entitlements: []string{"sync", "ai"}}.Has("ai"))
	assert.Equal(t, "https://api.dotnoteapp.com", DefaultCoreURL)
	assert.True(t, ValidServiceURL(DefaultCoreURL))
	assert.Equal(t, DefaultCoreURL, CloudEndpoints{}.WithDefaults().CoreURL)
	assert.Equal(t, "http://127.0.0.1:18080", CloudEndpoints{CoreURL: "http://127.0.0.1:18080"}.WithDefaults().CoreURL)
	assert.Equal(t, "Dotnote", DeviceName("\n"))
	assert.Equal(t, "desk", DeviceName(" desk\x00"))
	address, ok := LinkAddress("http://127.0.0.1:3000/link", "ABCD-EFGH")
	assert.True(t, ok)
	assert.Equal(t, "http://127.0.0.1:3000/link?code=ABCD-EFGH", address)
}

func TestValidServiceURLLocalhostNames(t *testing.T) {
	if !ValidServiceURL("http://app.dotnote.localhost/link") || ValidServiceURL("http://localhost.example.com") {
		t.Fatal("only loopback names may use plain http")
	}
}

func TestValidCoreURLRejectsPathQueryAndFragment(t *testing.T) {
	valid := []string{
		"https://api.dotnoteapp.com",
		"https://api.dotnoteapp.com/",
		"http://127.0.0.1:18080",
		"http://127.0.0.1:18080/",
		"http://localhost:8081",
	}
	for _, raw := range valid {
		if !ValidCoreURL(raw) {
			t.Fatalf("expected core URL %q to be valid", raw)
		}
	}
	invalid := []string{
		"http://app.dotnote.localhost/link",
		"https://api.dotnoteapp.com/config",
		"https://api.dotnoteapp.com/?x=1",
		"https://api.dotnoteapp.com/#core",
		"https://api.dotnoteapp.com/link?code=ABCD",
		"http://example.com",
	}
	for _, raw := range invalid {
		if ValidCoreURL(raw) {
			t.Fatalf("expected core URL %q to be rejected", raw)
		}
	}
	if !ValidServiceURL("http://app.dotnote.localhost/link") {
		t.Fatal("link URLs may keep a path")
	}
	if (CloudEndpoints{CoreURL: "https://api.dotnoteapp.com/link"}).Valid() {
		t.Fatal("endpoints must reject a core URL path")
	}
	if !(CloudEndpoints{CoreURL: "https://api.dotnoteapp.com/"}).Valid() {
		t.Fatal("endpoints must accept a trailing slash")
	}
}
