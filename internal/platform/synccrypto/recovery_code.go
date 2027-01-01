package synccrypto

import (
	"crypto/rand"
	"encoding/base32"
	"strings"
	"unicode"
)

const recoveryAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

var recoveryEncoding = base32.NewEncoding(recoveryAlphabet).WithPadding(base32.NoPadding)

func GenerateRecoveryCode() (RecoveryCode, error) {
	var code RecoveryCode
	if _, err := rand.Read(code.value[:]); err != nil {
		return RecoveryCode{}, ErrInvalid
	}
	return code, nil
}

func recoveryChecksum(raw []byte) byte {
	var crc byte
	for _, b := range raw {
		crc ^= b
		for i := 0; i < 8; i++ {
			if crc&0x80 != 0 {
				crc = crc<<1 ^ 0x07
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

func FormatRecoveryCode(code RecoveryCode) string {
	raw := make([]byte, 17)
	copy(raw, code.value[:])
	raw[16] = recoveryChecksum(raw[:16])
	encoded := recoveryEncoding.EncodeToString(raw)
	var out strings.Builder
	for i := 0; i < len(encoded); i += 4 {
		if i != 0 {
			out.WriteByte('-')
		}
		out.WriteString(encoded[i : i+4])
	}
	return out.String()
}

func RecoveryConfirmationGroup(code RecoveryCode) string {
	formatted := FormatRecoveryCode(code)
	return formatted[strings.LastIndexByte(formatted, '-')+1:]
}

func ParseRecoveryCode(input string) (RecoveryCode, error) {
	var code RecoveryCode
	var normalized strings.Builder
	for _, r := range input {
		if r == '-' || unicode.IsSpace(r) {
			continue
		}
		r = unicode.ToUpper(r)
		switch r {
		case 'O':
			r = '0'
		case 'I', 'L':
			r = '1'
		}
		if r > 127 || !strings.ContainsRune(recoveryAlphabet, r) {
			return code, ErrInvalid
		}
		normalized.WriteRune(r)
		if normalized.Len() > 28 {
			return code, ErrInvalid
		}
	}
	encoded := normalized.String()
	if len(encoded) != 28 {
		return code, ErrInvalid
	}
	raw, err := recoveryEncoding.DecodeString(encoded)
	if err != nil || len(raw) != 17 || recoveryEncoding.EncodeToString(raw) != encoded || recoveryChecksum(raw[:16]) != raw[16] {
		return code, ErrInvalid
	}
	copy(code.value[:], raw[:16])
	return code, nil
}
