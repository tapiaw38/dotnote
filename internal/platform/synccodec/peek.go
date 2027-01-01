package synccodec

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

func Peek(raw []byte) (string, string, error) {
	if !utf8.Valid(raw) {
		return "", "", ErrInvalid
	}
	var header struct {
		Format int    `json:"format"`
		Kind   string `json:"kind"`
		ID     string `json:"id"`
	}
	if err := json.Unmarshal(raw, &header); err != nil {
		return "", "", ErrInvalid
	}
	if header.Format > Format {
		return "", "", ErrUnsupportedFormat
	}
	if header.Format != Format {
		return "", "", ErrInvalid
	}
	switch header.Kind {
	case KindNote, KindNotebook, KindTemplate:
	default:
		return "", "", ErrInvalid
	}
	if strings.TrimSpace(header.ID) == "" {
		return "", "", ErrInvalid
	}
	return header.Kind, header.ID, nil
}
