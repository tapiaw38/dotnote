package coreapi

import (
	"context"
	"net/http"
	"time"

	"dotnote/internal/domain"
)

type accountJSON struct {
	Data struct {
		Plan *struct {
			Code string `json:"code"`
			Name string `json:"name"`
		} `json:"plan"`
		Entitlements []string `json:"entitlements"`
		Subscription *struct {
			State       string     `json:"state"`
			Status      string     `json:"status"`
			Gateway     string     `json:"gateway"`
			AccessUntil *time.Time `json:"access_until"`
		} `json:"subscription"`
		TrialEndsAt *time.Time `json:"trial_ends_at"`
		Storage     struct {
			QuotaBytes int64 `json:"quota_bytes"`
			UsedBytes  int64 `json:"used_bytes"`
		} `json:"storage"`
		AI struct {
			AllowanceMicroUSD int64 `json:"allowance_micro_usd"`
			TopUpMicroUSD     int64 `json:"topup_micro_usd"`
			TotalMicroUSD     int64 `json:"total_micro_usd"`
			UsedMicroUSD      int64 `json:"used_micro_usd"`
			RemainingMicroUSD int64 `json:"remaining_micro_usd"`
			UsedPercent       int   `json:"used_percent"`
			NearLimit         bool  `json:"near_limit"`
			WarningPercent    int   `json:"warning_percent"`
		} `json:"ai"`
	} `json:"data"`
}

func (c *client) GetAccount(ctx context.Context, baseURL, token string) (domain.CloudAccount, error) {
	var payload accountJSON
	if err := c.call(ctx, http.MethodGet, baseURL+"/profile/account", token, nil, &payload); err != nil {
		return domain.CloudAccount{}, err
	}
	account := domain.CloudAccount{
		SignedIn:     true,
		Entitlements: payload.Data.Entitlements,
		TrialEndsAt:  payload.Data.TrialEndsAt,
		Storage:      domain.AccountStorage{QuotaBytes: payload.Data.Storage.QuotaBytes, UsedBytes: payload.Data.Storage.UsedBytes},
		AI: domain.AccountAIUsage{
			AllowanceMicroUSD: payload.Data.AI.AllowanceMicroUSD,
			TopUpMicroUSD:     payload.Data.AI.TopUpMicroUSD,
			TotalMicroUSD:     payload.Data.AI.TotalMicroUSD,
			UsedMicroUSD:      payload.Data.AI.UsedMicroUSD,
			RemainingMicroUSD: payload.Data.AI.RemainingMicroUSD,
			UsedPercent:       payload.Data.AI.UsedPercent,
			NearLimit:         payload.Data.AI.NearLimit,
			WarningPercent:    payload.Data.AI.WarningPercent,
		},
	}
	if account.Entitlements == nil {
		account.Entitlements = []string{}
	}
	if payload.Data.Plan != nil {
		account.Plan = &domain.AccountPlan{Code: payload.Data.Plan.Code, Name: payload.Data.Plan.Name}
	}
	if payload.Data.Subscription != nil {
		account.Subscription = &domain.AccountSubscription{
			State: payload.Data.Subscription.State, Status: payload.Data.Subscription.Status,
			Gateway: payload.Data.Subscription.Gateway, AccessUntil: payload.Data.Subscription.AccessUntil,
		}
	}
	return account, nil
}
