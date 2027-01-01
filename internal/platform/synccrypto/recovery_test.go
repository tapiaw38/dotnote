package synccrypto

import (
	"bytes"
	"strings"
	"testing"
)

func TestRecoveryCodeAndWrap(t *testing.T) {
	key, _ := fixture(t)
	code, err := GenerateRecoveryCode()
	if err != nil {
		t.Fatal(err)
	}
	formatted := FormatRecoveryCode(code)
	decoded, err := ParseRecoveryCode(strings.ToLower(strings.ReplaceAll(formatted, "-", " ")))
	if err != nil || decoded != code {
		t.Fatal("code round trip")
	}
	if RecoveryConfirmationGroup(code) != formatted[len(formatted)-4:] {
		t.Fatal("last group")
	}
	chars := []byte(strings.ReplaceAll(formatted, "-", ""))
	for i, old := range chars {
		for j := range recoveryAlphabet {
			if old == recoveryAlphabet[j] {
				continue
			}
			changed := bytes.Clone(chars)
			changed[i] = recoveryAlphabet[j]
			if _, err := ParseRecoveryCode(string(changed)); err == nil {
				t.Fatalf("accepted mutation %d", i)
			}
		}
	}
	aad := RecoveryAAD{UserID: "u", LibraryID: "l", KeyID: key.KeyID()}
	salt, wrapped, err := Wrap(key, code, aad)
	if err != nil {
		t.Fatal(err)
	}
	if len(salt) != 32 || len(wrapped) < 32 || len(wrapped) > 256 {
		t.Fatal("invalid lengths")
	}
	unwrapped, err := Unwrap(code, salt, wrapped, aad)
	if err != nil || unwrapped != key {
		t.Fatal("unwrap failed")
	}
	wrong, _ := GenerateRecoveryCode()
	if _, err := Unwrap(wrong, salt, wrapped, aad); err == nil {
		t.Fatal("wrong code accepted")
	}
	for i := 0; i < 3; i++ {
		bad := aad
		switch i {
		case 0:
			bad.UserID += "x"
		case 1:
			bad.LibraryID += "x"
		case 2:
			bad.KeyID += "x"
		}
		if _, err := Unwrap(code, salt, wrapped, bad); err == nil {
			t.Fatal("aad accepted")
		}
	}
}

func TestRecoveryAmbiguousCharactersAndPadding(t *testing.T) {
	var code RecoveryCode
	text := FormatRecoveryCode(code)
	aliased := strings.ReplaceAll(strings.ReplaceAll(text, "0", "o"), "1", "l")
	parsed, err := ParseRecoveryCode(aliased)
	if err != nil || parsed != code {
		t.Fatal("aliases")
	}
	for _, alias := range []string{"i", "l"} {
		for n := 0; n < 256; n++ {
			code.value[0] = byte(n)
			text = FormatRecoveryCode(code)
			if strings.Contains(text, "1") {
				parsed, err = ParseRecoveryCode(strings.ReplaceAll(text, "1", alias))
				if err != nil || parsed != code {
					t.Fatal("one alias")
				}
				break
			}
		}
	}
}

func FuzzParseRecoveryCode(f *testing.F) {
	f.Add("0000-0000-0000-0000-0000-0000-0000")
	f.Fuzz(func(t *testing.T, text string) { _, _ = ParseRecoveryCode(text) })
}
