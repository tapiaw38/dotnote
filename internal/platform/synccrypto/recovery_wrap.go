package synccrypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/subtle"
)

type RecoveryAAD struct {
	UserID    string
	LibraryID string
	KeyID     string
}

func recoveryAEAD(code RecoveryCode, salt []byte) (cipher.AEAD, error) {
	if len(salt) != 32 {
		return nil, ErrInvalid
	}
	derived, err := derive(code.value[:], salt, "dotnote/v1/recovery", 32)
	if err != nil {
		return nil, ErrInvalid
	}
	block, err := aes.NewCipher(derived)
	if err != nil {
		return nil, ErrInvalid
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, ErrInvalid
	}
	return gcm, nil
}

func (aad RecoveryAAD) bytes() ([]byte, error) {
	return encodeAAD([]byte(aad.UserID), []byte(aad.LibraryID), []byte(aad.KeyID))
}

func Wrap(key LibraryKey, code RecoveryCode, aad RecoveryAAD) (salt, wrapped []byte, err error) {
	if subtle.ConstantTimeCompare([]byte(key.KeyID()), []byte(aad.KeyID)) != 1 {
		return nil, nil, ErrInvalid
	}
	authenticated, err := aad.bytes()
	if err != nil {
		return nil, nil, ErrInvalid
	}
	salt = make([]byte, 32)
	if _, err = rand.Read(salt); err != nil {
		return nil, nil, ErrInvalid
	}
	gcm, err := recoveryAEAD(code, salt)
	if err != nil {
		return nil, nil, ErrInvalid
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return nil, nil, ErrInvalid
	}
	return salt, gcm.Seal(nonce, nonce, key.value[:], authenticated), nil
}

func Unwrap(code RecoveryCode, salt, wrapped []byte, aad RecoveryAAD) (LibraryKey, error) {
	var key LibraryKey
	authenticated, err := aad.bytes()
	if err != nil {
		return key, ErrInvalid
	}
	gcm, err := recoveryAEAD(code, salt)
	if err != nil || len(wrapped) != 12+32+16 {
		return key, ErrInvalid
	}
	raw, err := gcm.Open(nil, wrapped[:12], wrapped[12:], authenticated)
	if err != nil {
		return key, ErrInvalid
	}
	copy(key.value[:], raw)
	if subtle.ConstantTimeCompare([]byte(key.KeyID()), []byte(aad.KeyID)) != 1 {
		return LibraryKey{}, ErrInvalid
	}
	return key, nil
}
