package config

import (
	"dotnote/internal/platform/fsutil/fsutiltest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestCheckElectronLockLiveAndDead(t *testing.T) {
	oldHost, oldAlive := hostname, processAlive
	hostname = func() (string, error) { return "qa-host", nil }
	processAlive = func(pid int) bool { return pid == os.Getpid() }
	t.Cleanup(func() { hostname, processAlive = oldHost, oldAlive })
	for _, tc := range []struct {
		name    string
		pid     int
		wantErr bool
	}{{"live", os.Getpid(), true}, {"dead", os.Getpid() + 999999, false}} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			target := "qa-host-" + strconv.Itoa(tc.pid)
			fsutiltest.Symlink(t, target, filepath.Join(dir, "SingletonLock"))
			err := CheckElectronLock(dir)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestTryAcquireLockFailsWhenHeldElsewhere(t *testing.T) {
	profile := Profile{Dir: t.TempDir()}
	first, err := profile.TryAcquireLock()
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if second, err := profile.TryAcquireLock(); err == nil {
		second.Close()
		t.Fatal("second lock unexpectedly succeeded")
	}
}
