package account

import (
	"time"

	"dotnote/internal/domain"
)

type (
	IdentityOutputData struct {
		ID    string `json:"id"`
		Email string `json:"email"`
		Name  string `json:"name"`
	}

	SessionOutputData struct {
		SignedIn bool               `json:"signedIn"`
		User     IdentityOutputData `json:"user"`
		CoreURL  string             `json:"coreUrl"`
	}

	SignInChallengeOutputData struct {
		UserCode string `json:"userCode"`
		LinkURL  string `json:"linkUrl"`
		Interval int    `json:"interval"`
	}

	SignInPollOutputData struct {
		Pending  bool               `json:"pending"`
		SignedIn bool               `json:"signedIn"`
		User     IdentityOutputData `json:"user"`
		CoreURL  string             `json:"coreUrl"`
	}

	PlanOutputData struct {
		Code string `json:"code"`
		Name string `json:"name"`
	}

	SubscriptionOutputData struct {
		State       string     `json:"state"`
		Status      string     `json:"status"`
		Gateway     string     `json:"gateway"`
		AccessUntil *time.Time `json:"accessUntil,omitempty"`
	}

	StorageOutputData struct {
		QuotaBytes     int64 `json:"quotaBytes"`
		UsedBytes      int64 `json:"usedBytes"`
		AvailableBytes int64 `json:"availableBytes"`
	}

	AIUsageOutputData struct {
		AllowanceMicroUSD int64 `json:"allowanceMicroUsd"`
		TopUpMicroUSD     int64 `json:"topUpMicroUsd"`
		TotalMicroUSD     int64 `json:"totalMicroUsd"`
		UsedMicroUSD      int64 `json:"usedMicroUsd"`
		RemainingMicroUSD int64 `json:"remainingMicroUsd"`
		UsedPercent       int   `json:"usedPercent"`
		NearLimit         bool  `json:"nearLimit"`
		WarningPercent    int   `json:"warningPercent"`
	}

	AccountOutputData struct {
		SignedIn     bool                    `json:"signedIn"`
		User         IdentityOutputData      `json:"user"`
		Plan         *PlanOutputData         `json:"plan"`
		Entitlements []string                `json:"entitlements"`
		Subscription *SubscriptionOutputData `json:"subscription"`
		TrialEndsAt  *time.Time              `json:"trialEndsAt,omitempty"`
		Storage      StorageOutputData       `json:"storage"`
		AI           AIUsageOutputData       `json:"ai"`
	}

	EndpointsOutputData struct {
		CoreURL string `json:"coreUrl"`
	}
)

func toIdentity(identity domain.AccountIdentity) IdentityOutputData {
	return IdentityOutputData{ID: identity.ID, Email: identity.Email, Name: identity.DisplayName()}
}

func toAccount(account domain.CloudAccount) AccountOutputData {
	data := AccountOutputData{
		SignedIn: account.SignedIn, User: toIdentity(account.Identity), Entitlements: account.Entitlements, TrialEndsAt: account.TrialEndsAt,
		Storage: StorageOutputData{QuotaBytes: account.Storage.QuotaBytes, UsedBytes: account.Storage.UsedBytes, AvailableBytes: account.Storage.AvailableBytes()},
		AI: AIUsageOutputData{
			AllowanceMicroUSD: account.AI.AllowanceMicroUSD, TopUpMicroUSD: account.AI.TopUpMicroUSD, TotalMicroUSD: account.AI.TotalMicroUSD,
			UsedMicroUSD: account.AI.UsedMicroUSD, RemainingMicroUSD: account.AI.RemainingMicroUSD, UsedPercent: account.AI.UsedPercent,
			NearLimit: account.AI.NearLimit, WarningPercent: account.AI.WarningPercent,
		},
	}
	if data.Entitlements == nil {
		data.Entitlements = []string{}
	}
	if account.Plan != nil {
		data.Plan = &PlanOutputData{Code: account.Plan.Code, Name: account.Plan.Name}
	}
	if account.Subscription != nil {
		data.Subscription = &SubscriptionOutputData{State: account.Subscription.State, Status: account.Subscription.Status, Gateway: account.Subscription.Gateway, AccessUntil: account.Subscription.AccessUntil}
	}
	return data
}
