package synccrypto

import (
	"bytes"
	"testing"
)

func TestBlobEntityIDFixedAndDistinct(t *testing.T) {
	key, _ := fixture(t)
	id := key.BlobEntityID("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.png")
	if id != "508afc1eb113fa9728c3af9efe61da63f44f7b0aff8781590d06ca9a191aa231" {
		t.Fatalf("blob id %s", id)
	}
	if !key.IsBlobEntity(id) {
		t.Fatal("blob id rejected")
	}
	if key.IsBlobEntity(key.EntityID("note", "n-123")) {
		t.Fatal("note id recognized as blob")
	}
	other, err := LibraryKeyFromBytes(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	if other.IsBlobEntity(id) {
		t.Fatal("foreign key accepted blob id")
	}
	if key.IsBlobEntity(id[:62] + "00") {
		t.Fatal("altered tag accepted")
	}
}
