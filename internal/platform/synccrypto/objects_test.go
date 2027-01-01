package synccrypto

import (
	"bytes"
	"compress/gzip"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func fixture(t *testing.T) (LibraryKey, ObjectAAD) {
	t.Helper()
	key, err := LibraryKeyFromBytes(bytes.Repeat([]byte{42}, 32))
	if err != nil {
		t.Fatal(err)
	}
	return key, ObjectAAD{UserID: "user", LibraryID: "library", EntityID: "entity", ObjectID: "object", Revision: 1}
}

func TestObjectRoundTripTamperingTruncationAndAAD(t *testing.T) {
	key, aad := fixture(t)
	compressed, err := Compress([]byte("private note"))
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := Seal(key, aad, compressed)
	if err != nil {
		t.Fatal(err)
	}
	other, err := Seal(key, aad, compressed)
	if err != nil || bytes.Equal(sealed, other) {
		t.Fatal("randomized seal failed")
	}
	opened, err := Open(key, aad, sealed)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := Decompress(opened)
	if err != nil || string(plain) != "private note" {
		t.Fatal("round trip failed")
	}
	for i := range sealed {
		altered := bytes.Clone(sealed)
		altered[i] ^= 1
		if _, err := Open(key, aad, altered); err == nil {
			t.Fatalf("altered byte %d accepted", i)
		}
	}
	for i := 0; i < len(sealed); i++ {
		if _, err := Open(key, aad, sealed[:i]); err == nil {
			t.Fatalf("truncated %d accepted", i)
		}
	}
	variants := []ObjectAAD{aad, aad, aad, aad, aad}
	variants[0].UserID += "x"
	variants[1].LibraryID += "x"
	variants[2].EntityID += "x"
	variants[3].ObjectID += "x"
	variants[4].Revision++
	for _, variant := range variants {
		if _, err := Open(key, variant, sealed); err == nil {
			t.Fatal("invalid aad accepted")
		}
	}
}

func TestDecompressionLimit(t *testing.T) {
	var out bytes.Buffer
	writer := gzip.NewWriter(&out)
	_, _ = writer.Write(bytes.Repeat([]byte("x"), MaxDecompressedSize+1))
	_ = writer.Close()
	if _, err := Decompress(out.Bytes()); err == nil {
		t.Fatal("gzip bomb accepted")
	}
}

func TestSecretRedaction(t *testing.T) {
	key, _ := fixture(t)
	code, err := GenerateRecoveryCode()
	if err != nil {
		t.Fatal(err)
	}
	keyText := hex.EncodeToString(key.value[:])
	codeText := FormatRecoveryCode(code)
	for _, item := range []any{key, &key, code, &code} {
		for _, pattern := range []string{"%v", "%+v", "%#v"} {
			got := fmt.Sprintf(pattern, item)
			if strings.Contains(got, keyText) || strings.Contains(got, codeText) || strings.Contains(got, "42 42") {
				t.Fatalf("secret exposed: %s", got)
			}
		}
		encoded, err := json.Marshal(item)
		if err != nil || strings.Contains(string(encoded), keyText) || strings.Contains(string(encoded), codeText) {
			t.Fatal("json leaked")
		}
	}
}

func FuzzOpen(f *testing.F) {
	f.Add([]byte{1})
	f.Fuzz(func(t *testing.T, data []byte) { key, aad := fixture(t); _, _ = Open(key, aad, data) })
}
