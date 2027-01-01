package synccrypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

func (key LibraryKey) BlobEntityID(id string) string {
	idKey, _ := derive(key.value[:], nil, "dotnote/v1/entity-id", 32)
	mac := hmac.New(sha256.New, idKey)
	_, _ = mac.Write([]byte("blob"))
	_, _ = mac.Write([]byte{0})
	_, _ = mac.Write([]byte(id))
	prefix := mac.Sum(nil)[:24]
	classKey, _ := derive(key.value[:], nil, "dotnote/v1/blob-class", 32)
	tag := hmac.New(sha256.New, classKey)
	_, _ = tag.Write(prefix)
	return hex.EncodeToString(append(prefix, tag.Sum(nil)[:8]...))
}

func (key LibraryKey) IsBlobEntity(entityID string) bool {
	raw, err := hex.DecodeString(entityID)
	if err != nil || len(raw) != 32 || hex.EncodeToString(raw) != entityID {
		return false
	}
	classKey, _ := derive(key.value[:], nil, "dotnote/v1/blob-class", 32)
	tag := hmac.New(sha256.New, classKey)
	_, _ = tag.Write(raw[:24])
	return hmac.Equal(raw[24:], tag.Sum(nil)[:8])
}
