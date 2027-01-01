package synccrypto

import (
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
)

var ErrInvalid = errors.New("invalid encrypted data")

type LibraryKey struct{ value [32]byte }

type RecoveryCode struct{ value [16]byte }

func (LibraryKey) Format(state fmt.State, verb rune)   { _, _ = io.WriteString(state, "[REDACTED]") }
func (LibraryKey) MarshalJSON() ([]byte, error)        { return []byte(`"[REDACTED]"`), nil }
func (RecoveryCode) Format(state fmt.State, verb rune) { _, _ = io.WriteString(state, "[REDACTED]") }
func (RecoveryCode) MarshalJSON() ([]byte, error)      { return []byte(`"[REDACTED]"`), nil }

func GenerateLibraryKey() (LibraryKey, error) {
	var key LibraryKey
	if _, err := rand.Read(key.value[:]); err != nil {
		return LibraryKey{}, ErrInvalid
	}
	return key, nil
}

func LibraryKeyFromBytes(raw []byte) (LibraryKey, error) {
	var key LibraryKey
	if len(raw) != len(key.value) {
		return key, ErrInvalid
	}
	copy(key.value[:], raw)
	return key, nil
}

func (key LibraryKey) Bytes() []byte { return append([]byte(nil), key.value[:]...) }

func derive(secret, salt []byte, info string, length int) ([]byte, error) {
	key, err := hkdf.Key(sha256.New, secret, salt, info, length)
	if err != nil {
		return nil, ErrInvalid
	}
	return key, nil
}

func (key LibraryKey) KeyID() string {
	id, _ := derive(key.value[:], nil, "dotnote/v1/key-id", 16)
	return hex.EncodeToString(id)
}

func (key LibraryKey) EntityID(kind, id string) string {
	subkey, _ := derive(key.value[:], nil, "dotnote/v1/entity-id", 32)
	mac := hmac.New(sha256.New, subkey)
	_, _ = mac.Write([]byte(kind))
	_, _ = mac.Write([]byte{0})
	_, _ = mac.Write([]byte(id))
	return hex.EncodeToString(mac.Sum(nil))
}

func GenerateObjectID() (string, error) {
	var id [32]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", ErrInvalid
	}
	return hex.EncodeToString(id[:]), nil
}
