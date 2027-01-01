package mobile

import (
	"encoding/json"

	"dotnote/internal/usecases/cloudsync"
)

func encodeEvent(args ...any) string {
	if args == nil {
		args = []any{}
	}
	encoded, err := json.Marshal(args)
	if err != nil {
		return "[]"
	}
	return string(encoded)
}

func statusPayload(status cloudsync.StatusOutputData) string {
	return encodeEvent(status)
}
