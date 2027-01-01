package synccrypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"math"
)

const objectVersion byte = 1
const objectHeaderSize = 1 + 32 + 12

type ObjectAAD struct {
	UserID    string
	LibraryID string
	EntityID  string
	ObjectID  string
	Revision  uint64
}

func encodeAAD(fields ...[]byte) ([]byte, error) {
	var result []byte
	for _, field := range fields {
		if uint64(len(field)) > math.MaxUint32 {
			return nil, ErrInvalid
		}
		var size [4]byte
		binary.BigEndian.PutUint32(size[:], uint32(len(field)))
		result = append(result, size[:]...)
		result = append(result, field...)
	}
	return result, nil
}

func (aad ObjectAAD) bytes() ([]byte, error) {
	var rev [8]byte
	binary.BigEndian.PutUint64(rev[:], aad.Revision)
	return encodeAAD([]byte(aad.UserID), []byte(aad.LibraryID), []byte(aad.EntityID), []byte(aad.ObjectID), rev[:])
}

func objectAEAD(key LibraryKey, salt []byte) (cipher.AEAD, error) {
	derived, err := derive(key.value[:], salt, "dotnote/v1/object", 32)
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

func Seal(key LibraryKey, aad ObjectAAD, plaintext []byte) ([]byte, error) {
	authenticated, err := aad.bytes()
	if err != nil {
		return nil, ErrInvalid
	}
	header := make([]byte, objectHeaderSize)
	header[0] = objectVersion
	if _, err := rand.Read(header[1:]); err != nil {
		return nil, ErrInvalid
	}
	gcm, err := objectAEAD(key, header[1:33])
	if err != nil {
		return nil, ErrInvalid
	}
	return gcm.Seal(header, header[33:45], plaintext, authenticated), nil
}

func Open(key LibraryKey, aad ObjectAAD, object []byte) ([]byte, error) {
	if len(object) < objectHeaderSize+16 || object[0] != objectVersion {
		return nil, ErrInvalid
	}
	authenticated, err := aad.bytes()
	if err != nil {
		return nil, ErrInvalid
	}
	gcm, err := objectAEAD(key, object[1:33])
	if err != nil {
		return nil, ErrInvalid
	}
	plaintext, err := gcm.Open(nil, object[33:45], object[45:], authenticated)
	if err != nil {
		return nil, ErrInvalid
	}
	return plaintext, nil
}
