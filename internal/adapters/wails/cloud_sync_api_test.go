package wailsadapter

import (
	"context"
	"encoding/json"
	"testing"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/cloudsync"
)

type confirmSyncStub struct {
	input cloudsync.ConfirmSyncSetupInput
}

func (s *confirmSyncStub) Execute(_ context.Context, input cloudsync.ConfirmSyncSetupInput) (*cloudsync.ConfirmSyncSetupOutput, apperrors.ApplicationError) {
	s.input = input
	return &cloudsync.ConfirmSyncSetupOutput{Data: cloudsync.StatusOutputData{Phase: "idle", Reason: ""}}, nil
}

func TestCloudSyncConfirmRequestAndResponse(t *testing.T) {
	stub := &confirmSyncStub{}
	api := newCloudSyncAPI(cloudsync.Usecases{ConfirmSetup: stub}, &profileAccess{})
	var request ConfirmSyncSetupRequest
	if err := json.Unmarshal([]byte(`{"lastGroup":"ABCD"}`), &request); err != nil {
		t.Fatal(err)
	}
	out, err := api.ConfirmSyncSetup(request)
	if err != nil || stub.input.LastGroup != "ABCD" {
		t.Fatal(err)
	}
	data, err := json.Marshal(out)
	if err != nil || string(data) != `{"data":{"compressImages":false,"phase":"idle","reason":"","lastSyncedAt":null,"pending":0,"conflicts":0,"skipped":0}}` {
		t.Fatal(string(data), err)
	}
}
