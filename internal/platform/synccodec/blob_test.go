package synccodec

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"

	"dotnote/internal/domain"
)

func blobFixture(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]) + ".bin"
}

func TestBlobRoundTripAndRejects(t *testing.T) {
	data := []byte("attachment-bytes")
	id := blobFixture(data)
	raw, err := EncodeBlob(id, data)
	if err != nil {
		t.Fatal(err)
	}
	gotID, got, err := DecodeBlob(raw)
	if err != nil || gotID != id || !bytes.Equal(got, data) {
		t.Fatalf("%s %q %v", gotID, got, err)
	}
	if _, err := EncodeBlob("nope", data); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if _, err := EncodeBlob(id, nil); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	bad := append([]byte(nil), raw...)
	bad[len(bad)-1] ^= 1
	if _, _, err := DecodeBlob(bad); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	huge := make([]byte, blobHeaderLimit+1)
	framed := append([]byte{0, 0, 2, 1}, huge...)
	if _, _, err := DecodeBlob(framed); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	if _, _, err := DecodeBlob([]byte{0, 0, 0, 9, '{'}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	over := make([]byte, domain.MaxAttachmentBytes+1)
	if _, err := EncodeBlob(blobFixture(over[:domain.MaxAttachmentBytes]), over); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
}

func FuzzDecodeBlob(f *testing.F) {
	data := []byte("seed")
	raw, err := EncodeBlob(blobFixture(data), data)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(raw)
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, raw []byte) {
		_, _, _ = DecodeBlob(raw)
	})
}
