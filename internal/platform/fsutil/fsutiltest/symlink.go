package fsutiltest

import (
	"os"
	"testing"
)

func Symlink(t testing.TB, target, link string) {
	t.Helper()
	err := os.Symlink(target, link)
	if err == nil {
		return
	}
	if lacksSymlinkPrivilege(err) && os.Getenv("CI") == "" {
		t.Skipf("this system does not allow creating symlinks: %v", err)
	}
	t.Fatal(err)
}
