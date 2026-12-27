package libraryfile

import (
	"os"
	"path/filepath"
)

const Name = "library.sqlite"

func Path(profileDir string) string { return filepath.Join(profileDir, Name) }

func Owns(profileDir, path string) bool {
	info, err := os.Stat(path)
	if err != nil || profileDir == "" {
		return false
	}
	for _, suffix := range []string{"", "-wal", "-shm"} {
		owned, err := os.Stat(Path(profileDir) + suffix)
		if err == nil && os.SameFile(info, owned) {
			return true
		}
	}
	return false
}
