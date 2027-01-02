package synccodec

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
)

func TestImageVariantRoundTripAndOldDecoderRejects(t *testing.T) {
	data := []byte{0xff, 0xd8, 0xff, 0x01, 0x02, 0x03}
	sum := sha256.Sum256(data)
	stored := hex.EncodeToString(sum[:]) + ".jpg"
	original := sha256.Sum256([]byte("original-png"))
	id := hex.EncodeToString(original[:]) + ".png"
	raw, err := EncodeImageVariant(id, stored, data)
	if err != nil {
		t.Fatal(err)
	}
	got, err := DecodeAttachment(raw)
	if err != nil || got.Kind != "image-variant" || got.ID != id || got.Stored != stored || !bytes.Equal(got.Data, data) {
		t.Fatalf("%+v %v", got, err)
	}
	if _, _, err := DecodeBlob(raw); !errors.Is(err, ErrInvalid) {
		t.Fatalf("old decoder accepted variant: %v", err)
	}
	bad := append([]byte(nil), data...)
	bad[len(bad)-1] ^= 1
	if _, err := EncodeImageVariant(id, stored, bad); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
}
