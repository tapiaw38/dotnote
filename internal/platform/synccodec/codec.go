package synccodec

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode/utf8"
)

var (
	ErrInvalid           = errors.New("invalid sync content")
	ErrUnsupportedFormat = errors.New("unsupported sync content format")
	ErrIdentityMismatch  = errors.New("sync content identity mismatch")
)

func encode(kind, id string, value any) ([]byte, error) {
	if strings.TrimSpace(id) == "" {
		return nil, ErrInvalid
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil, ErrInvalid
	}
	return json.Marshal(envelope{Format: Format, Kind: kind, ID: id, Data: data})
}

func decode(raw []byte, kind, id string, value any) error {
	if !utf8.Valid(raw) || strings.TrimSpace(id) == "" {
		return ErrInvalid
	}
	var header struct {
		Format int `json:"format"`
	}
	if err := json.Unmarshal(raw, &header); err != nil {
		return ErrInvalid
	}
	if header.Format > Format {
		return ErrUnsupportedFormat
	}
	if header.Format != Format {
		return ErrInvalid
	}
	if err := rejectDuplicates(raw); err != nil {
		return ErrInvalid
	}
	var item envelope
	if err := validateShape(raw, item); err != nil {
		return ErrInvalid
	}
	if err := decodeStrict(raw, &item); err != nil || len(item.Data) == 0 || bytes.Equal(item.Data, []byte("null")) {
		return ErrInvalid
	}
	if item.Kind != kind || item.ID != id {
		return ErrIdentityMismatch
	}
	if err := validateShape(item.Data, value); err != nil {
		return ErrInvalid
	}
	if err := decodeStrict(item.Data, value); err != nil {
		return ErrInvalid
	}
	return nil
}

func decodeStrict(raw []byte, value any) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return ErrInvalid
	}
	return nil
}

func rejectDuplicates(raw []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	return checkValue(decoder)
}

func checkValue(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seen := map[string]bool{}
		for decoder.More() {
			key, err := decoder.Token()
			if err != nil {
				return err
			}
			name, ok := key.(string)
			if !ok || seen[name] {
				return ErrInvalid
			}
			seen[name] = true
			if err := checkValue(decoder); err != nil {
				return err
			}
		}
	case '[':
		for decoder.More() {
			if err := checkValue(decoder); err != nil {
				return err
			}
		}
	default:
		return ErrInvalid
	}
	_, err = decoder.Token()
	return err
}
