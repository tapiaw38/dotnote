package synccodec

import (
	"encoding/binary"
	"encoding/json"
	"strings"

	"dotnote/internal/domain"
)

type variantHeader struct {
	Format int    `json:"format"`
	Kind   string `json:"kind"`
	ID     string `json:"id"`
	Stored string `json:"stored"`
}

type BlobContent struct {
	Kind   string
	ID     string
	Stored string
	Data   []byte
}

func EncodeImageVariant(id, stored string, data []byte) ([]byte, error) {
	if !validVariant(id, stored, data) {
		return nil, ErrInvalid
	}
	header, err := json.Marshal(variantHeader{Format: Format, Kind: "image-variant", ID: id, Stored: stored})
	if err != nil || len(header) == 0 || len(header) > blobHeaderLimit {
		return nil, ErrInvalid
	}
	raw := make([]byte, 4+len(header)+len(data))
	binary.BigEndian.PutUint32(raw[:4], uint32(len(header)))
	copy(raw[4:], header)
	copy(raw[4+len(header):], data)
	if len(raw)+blobSealOverhead > domain.MaxAttachmentBytes+1024 {
		return nil, ErrInvalid
	}
	return raw, nil
}

func DecodeAttachment(raw []byte) (BlobContent, error) {
	if id, data, err := DecodeBlob(raw); err == nil {
		return BlobContent{Kind: "blob", ID: id, Stored: id, Data: data}, nil
	} else if err == ErrUnsupportedFormat {
		return BlobContent{}, err
	}
	header, data, err := splitBlob(raw)
	if err != nil {
		return BlobContent{}, err
	}
	var item variantHeader
	if err := decodeStrict(header, &item); err != nil || item.Kind != "image-variant" || !validVariant(item.ID, item.Stored, data) {
		return BlobContent{}, ErrInvalid
	}
	return BlobContent{Kind: "image-variant", ID: item.ID, Stored: item.Stored, Data: append([]byte(nil), data...)}, nil
}

func splitBlob(raw []byte) ([]byte, []byte, error) {
	if len(raw) < 5 || len(raw)+blobSealOverhead > domain.MaxAttachmentBytes+1024 {
		return nil, nil, ErrInvalid
	}
	size := binary.BigEndian.Uint32(raw[:4])
	if size == 0 || size > blobHeaderLimit || int(size) > len(raw)-4 {
		return nil, nil, ErrInvalid
	}
	header := raw[4 : 4+size]
	var probe struct {
		Format int `json:"format"`
	}
	if err := json.Unmarshal(header, &probe); err != nil {
		return nil, nil, ErrInvalid
	}
	if probe.Format > Format {
		return nil, nil, ErrUnsupportedFormat
	}
	if probe.Format != Format || rejectDuplicates(header) != nil {
		return nil, nil, ErrInvalid
	}
	return header, raw[4+size:], nil
}

func validVariant(id, stored string, data []byte) bool {
	if !blobIDPattern.MatchString(id) || !blobIDPattern.MatchString(stored) || id == stored {
		return false
	}
	if !validBlob(stored, data) {
		return false
	}
	ext := strings.SplitN(stored, ".", 2)[1]
	return ext == imageExtension(data)
}

func imageExtension(data []byte) string {
	if len(data) >= 24 && string(data[:8]) == "\x89PNG\r\n\x1a\n" && string(data[12:16]) == "IHDR" {
		return "png"
	}
	if len(data) > 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff {
		return "jpg"
	}
	if len(data) >= 12 && (string(data[:6]) == "GIF87a" || string(data[:6]) == "GIF89a") {
		return "gif"
	}
	if len(data) >= 16 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return "webp"
	}
	return ""
}
