package cloudsync

type StatusOutputData struct {
	Phase        string `json:"phase"`
	Reason       string `json:"reason"`
	LastSyncedAt *int64 `json:"lastSyncedAt"`
	Pending      int    `json:"pending"`
	Conflicts    int    `json:"conflicts"`
	Skipped      int    `json:"skipped"`
}

type SetupOutputData struct {
	Mode         string `json:"mode"`
	RecoveryCode string `json:"recoveryCode,omitempty"`
}

type CodeOutputData struct {
	RecoveryCode string `json:"recoveryCode"`
}
