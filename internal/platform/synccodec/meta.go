package synccodec

import (
	"bytes"
	"encoding/json"
	"math/big"
	"reflect"
	"strconv"
	"strings"
)

func losslessTemplateMeta(raw []byte, meta map[string]any) bool {
	var env envelope
	var data map[string]json.RawMessage
	if json.Unmarshal(raw, &env) != nil || json.Unmarshal(env.Data, &data) != nil {
		return false
	}
	reencoded, err := json.Marshal(meta)
	if err != nil {
		return false
	}
	original, err := decodeMetaNumbers(data["meta"])
	if err != nil {
		return false
	}
	decoded, err := decodeMetaNumbers(reencoded)
	return err == nil && equalJSONValue(original, decoded)
}

func boundedDecimal(value string) bool {
	if len(value) > 256 {
		return false
	}
	index := strings.IndexAny(value, "eE")
	if index < 0 {
		return true
	}
	exponent, err := strconv.Atoi(value[index+1:])
	return err == nil && exponent >= -400 && exponent <= 400
}

func decodeMetaNumbers(raw []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	err := decoder.Decode(&value)
	return value, err
}

func equalJSONValue(a, b any) bool {
	switch left := a.(type) {
	case json.Number:
		right, ok := b.(json.Number)
		if !ok || !boundedDecimal(string(left)) || !boundedDecimal(string(right)) {
			return false
		}
		l, lok := new(big.Rat).SetString(string(left))
		r, rok := new(big.Rat).SetString(string(right))
		return lok && rok && l.Cmp(r) == 0
	case []any:
		right, ok := b.([]any)
		if !ok || len(left) != len(right) {
			return false
		}
		for i := range left {
			if !equalJSONValue(left[i], right[i]) {
				return false
			}
		}
		return true
	case map[string]any:
		right, ok := b.(map[string]any)
		if !ok || len(left) != len(right) {
			return false
		}
		for key, value := range left {
			other, exists := right[key]
			if !exists || !equalJSONValue(value, other) {
				return false
			}
		}
		return true
	default:
		return reflect.DeepEqual(a, b)
	}
}
