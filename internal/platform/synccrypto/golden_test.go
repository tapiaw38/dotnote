package synccrypto

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestGoldenKeysAndObject(t *testing.T) {
	key, aad := fixture(t)
	derived, err := derive(key.value[:], nil, "dotnote/v1/entity-id", 32)
	if err != nil || hex.EncodeToString(derived) != "c9e5529284d0f755f5c53dfabe5d073d481c5cabdbaec8d02e108d36cd92cc42" {
		t.Fatal("entity subkey changed")
	}
	for _, vector := range []struct {
		secret         []byte
		info, expected string
	}{
		{key.value[:], "dotnote/v1/object", "749bccac11678d81266996fe58f8bc20d80e887762a958417791810c72acdc6e"},
		{key.value[:], "dotnote/v1/key-id", "532f5d1d65183789a4fbffb2430a0c293841ce3fa9f12dc5a39fa56023d57e8e"},
		{bytes.Repeat([]byte{7}, 16), "dotnote/v1/recovery", "59eea12ac0dad20be1fbb112a56e1f95d95e90ad38ec5ed192003d15b73b56db"},
	} {
		got, err := derive(vector.secret, bytes.Repeat([]byte{9}, 32), vector.info, 32)
		if err != nil || hex.EncodeToString(got) != vector.expected {
			t.Fatalf("subkey changed: %s", vector.info)
		}
	}
	if key.KeyID() != "fda48c94c8aa4d8092b06231d53ce7b6" {
		t.Fatal("key id changed")
	}
	if key.EntityID("note", "n-123") != "8972eb97cdfc705f6b5eefcf3d400f5be7dc71ec6796cd737f298eff010e6cae" {
		t.Fatal("entity id changed")
	}
	object, err := hex.DecodeString("01975d78147ababaa24272c576547ac08fb16e2090d38939652126a07270dda7e36dad5bf696d1e8ec2e2e8edbdccabb3c73085bc9e2463ade8ba8b019011e85d7a8d46f4b0304b7fbb5c6")
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := Open(key, aad, object)
	if err != nil || string(plaintext) != "golden content" {
		t.Fatal("golden object failed")
	}
}
