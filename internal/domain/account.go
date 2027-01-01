package domain

import (
	"net/url"
	"strings"
	"time"
)

const DefaultCoreURL = "https://api.dotnoteapp.com"

type CloudEndpoints struct {
	AuthURL string
	CoreURL string
}

type DeviceChallenge struct {
	UserCode string
	LinkURL  string
	Interval int
}

type AccountIdentity struct {
	ID    string
	Email string
	Name  string
}

type AccountPlan struct {
	Code string
	Name string
}

type AccountSubscription struct {
	State       string
	Status      string
	Gateway     string
	AccessUntil *time.Time
}

type AccountStorage struct {
	QuotaBytes int64
	UsedBytes  int64
}

type AccountAIUsage struct {
	AllowanceMicroUSD int64
	TopUpMicroUSD     int64
	TotalMicroUSD     int64
	UsedMicroUSD      int64
	RemainingMicroUSD int64
	UsedPercent       int
	NearLimit         bool
	WarningPercent    int
}

type CloudAccount struct {
	SignedIn     bool
	Identity     AccountIdentity
	Plan         *AccountPlan
	Entitlements []string
	Subscription *AccountSubscription
	TrialEndsAt  *time.Time
	Storage      AccountStorage
	AI           AccountAIUsage
}

func (e CloudEndpoints) Normalized() CloudEndpoints {
	return CloudEndpoints{AuthURL: strings.TrimRight(strings.TrimSpace(e.AuthURL), "/"), CoreURL: strings.TrimRight(strings.TrimSpace(e.CoreURL), "/")}
}

func (e CloudEndpoints) WithDefaults() CloudEndpoints {
	normalized := e.Normalized()
	if normalized.CoreURL == "" {
		normalized.CoreURL = DefaultCoreURL
	}
	return normalized
}

func (e CloudEndpoints) Valid() bool {
	normalized := e.Normalized()
	if !ValidCoreURL(normalized.CoreURL) {
		return false
	}
	return normalized.AuthURL == "" || ValidServiceURL(normalized.AuthURL)
}

func DeviceName(raw string) string {
	var name []rune
	for _, char := range strings.TrimSpace(raw) {
		if char < 32 || char == 127 {
			continue
		}
		name = append(name, char)
		if len(name) == 64 {
			break
		}
	}
	trimmed := strings.TrimSpace(string(name))
	if trimmed == "" {
		return "Dotnote"
	}
	return trimmed
}

func LinkAddress(linkURL, userCode string) (string, bool) {
	if !ValidServiceURL(linkURL) || strings.TrimSpace(userCode) == "" {
		return "", false
	}
	parsed, err := url.Parse(linkURL)
	if err != nil {
		return "", false
	}
	query := parsed.Query()
	query.Set("code", userCode)
	parsed.RawQuery = query.Encode()
	return parsed.String(), true
}

func ValidCoreURL(raw string) bool {
	if !ValidServiceURL(raw) {
		return false
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return parsed.Path == "" || parsed.Path == "/"
}

func ValidServiceURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return false
	}
	if parsed.Scheme == "https" {
		return true
	}
	host := parsed.Hostname()
	return parsed.Scheme == "http" && (host == "localhost" || strings.HasSuffix(host, ".localhost") || host == "127.0.0.1" || host == "::1")
}

func ValidTransferURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.Fragment != "" {
		return false
	}
	if parsed.Scheme == "https" {
		return true
	}
	host := parsed.Hostname()
	return parsed.Scheme == "http" && (host == "localhost" || host == "127.0.0.1" || host == "::1")
}

func (i AccountIdentity) DisplayName() string {
	if name := strings.TrimSpace(i.Name); name != "" {
		return name
	}
	if email := strings.TrimSpace(i.Email); email != "" {
		return email
	}
	return strings.TrimSpace(i.ID)
}

func (s AccountStorage) AvailableBytes() int64 {
	if s.UsedBytes >= s.QuotaBytes {
		return 0
	}
	return s.QuotaBytes - s.UsedBytes
}

func (a CloudAccount) Has(entitlement string) bool {
	for _, item := range a.Entitlements {
		if item == entitlement {
			return true
		}
	}
	return false
}

func ValidRemoteKey(key string) bool {
	if key == "" || strings.HasPrefix(key, "/") || strings.Contains(key, "..") || strings.ContainsAny(key, "\\\x00") {
		return false
	}
	return strings.HasPrefix(key, "v1/")
}
