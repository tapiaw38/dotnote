package synccodec

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"strings"

	"dotnote/internal/domain"
)

const blobHeaderLimit = 512
const blobSealOverhead = 61

var blobIDPattern = regexp.MustCompile(`^[a-f0-9]{64}\.[a-z0-9]{1,10}$`)

type blobHeader struct {
	Format int    `json:"format"`
	Kind   string `json:"kind"`
	ID     string `json:"id"`
}

func EncodeBlob(id string, data []byte) ([]byte, error) {
	if !validBlob(id, data) {
		return nil, ErrInvalid
	}
	header, err := json.Marshal(blobHeader{Format: Format, Kind: "blob", ID: id})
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

func DecodeBlob(raw []byte) (string, []byte, error) {
	if len(raw) < 5 || len(raw)+blobSealOverhead > domain.MaxAttachmentBytes+1024 {
		return "", nil, ErrInvalid
	}
	size := binary.BigEndian.Uint32(raw[:4])
	if size == 0 || size > blobHeaderLimit || int(size) > len(raw)-4 {
		return "", nil, ErrInvalid
	}
	header := raw[4 : 4+size]
	var probe struct {
		Format int `json:"format"`
	}
	if err := json.Unmarshal(header, &probe); err != nil {
		return "", nil, ErrInvalid
	}
	if probe.Format > Format {
		return "", nil, ErrUnsupportedFormat
	}
	if probe.Format != Format || rejectDuplicates(header) != nil {
		return "", nil, ErrInvalid
	}
	var item blobHeader
	if err := decodeStrict(header, &item); err != nil || item.Kind != "blob" || !blobIDPattern.MatchString(item.ID) {
		return "", nil, ErrInvalid
	}
	data := raw[4+size:]
	if !validBlob(item.ID, data) {
		return "", nil, ErrInvalid
	}
	return item.ID, append([]byte(nil), data...), nil
}

func validBlob(id string, data []byte) bool {
	if !blobIDPattern.MatchString(id) || len(data) == 0 || len(data) > domain.MaxAttachmentBytes {
		return false
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]) == strings.SplitN(id, ".", 2)[0]
}
