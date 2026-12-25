package unixsocket

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
)

const MaxPathLength = 104

func ProfilePath(profile string, elements ...string) string {
	natural := filepath.Join(append([]string{profile}, elements...)...)
	if len(natural) < MaxPathLength {
		return natural
	}
	sum := sha256.Sum256([]byte(filepath.Clean(profile)))
	return filepath.Join(os.TempDir(), "dotnote-"+hex.EncodeToString(sum[:6]), filepath.Base(natural))
}
