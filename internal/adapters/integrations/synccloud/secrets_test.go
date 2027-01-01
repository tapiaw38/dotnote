package synccloud

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"dotnote/internal/platform/synccrypto"
)

type fakeSecrets struct {
	values map[string]string
	err    error
}

func (f *fakeSecrets) Get(key string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	v, ok := f.values[key]
	if !ok {
		return "", errors.New("missing")
	}
	return v, nil
}
func (f *fakeSecrets) Set(key, value string) error {
	if f.err != nil {
		return f.err
	}
	f.values[key] = value
	return nil
}
func (f *fakeSecrets) Delete(key string) error {
	if f.err != nil {
		return f.err
	}
	delete(f.values, key)
	return nil
}

func TestSecretStoreScopesAndRedacts(t *testing.T) {
	backend := &fakeSecrets{values: map[string]string{}}
	alice := NewSecretStoreWithBackend(backend, "alice")
	bob := NewSecretStoreWithBackend(backend, "bob")
	key, err := synccrypto.GenerateLibraryKey()
	if err != nil {
		t.Fatal(err)
	}
	code, err := synccrypto.GenerateRecoveryCode()
	if err != nil {
		t.Fatal(err)
	}
	if err := alice.SaveLibraryKey(key); err != nil {
		t.Fatal(err)
	}
	if err := alice.SaveRecoveryCode(code); err != nil {
		t.Fatal(err)
	}
	got, err := alice.LoadLibraryKey()
	if err != nil || !bytes.Equal(got.Bytes(), key.Bytes()) {
		t.Fatal("key roundtrip")
	}
	recovered, err := alice.LoadRecoveryCode()
	if err != nil || synccrypto.FormatRecoveryCode(recovered) != synccrypto.FormatRecoveryCode(code) {
		t.Fatal("code roundtrip")
	}
	if _, err := bob.LoadLibraryKey(); !errors.Is(err, ErrKeyring) {
		t.Fatal("scope")
	}
	for _, pattern := range []string{"%v", "%+v", "%#v"} {
		printed := fmt.Sprintf(pattern, alice)
		for _, secret := range backend.values {
			if strings.Contains(printed, secret) {
				t.Fatal("secret in formatting")
			}
		}
	}
	if err := alice.DeleteLibraryKey(); err != nil {
		t.Fatal(err)
	}
	if err := alice.DeleteRecoveryCode(); err != nil {
		t.Fatal(err)
	}
	if len(backend.values) != 0 {
		t.Fatal("delete")
	}
	backend.err = errors.New("sensitive backend error")
	if err := alice.SaveLibraryKey(key); !errors.Is(err, ErrKeyring) || strings.Contains(err.Error(), "sensitive") {
		t.Fatal("keyring failure")
	}
}
