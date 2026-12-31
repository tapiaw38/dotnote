package config

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProfileLockMigrationProcesses(t *testing.T) {
	if os.Getenv("DOTNOTE_LOCK_HELPER") == "1" {
		profile := Profile{Dir: os.Getenv("DOTNOTE_CURRENT"), LegacyDir: os.Getenv("DOTNOTE_LEGACY")}
		lockDirectorySelected = func(dir string) {
			lockDirectorySelected = func(string) {}
			fmt.Println("selected")
			_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		}
		lock, err := profile.TryAcquireLock()
		if err == nil {
			lock.Close()
			fmt.Println("acquired")
		} else {
			fmt.Println("blocked")
		}
		return
	}
	base := t.TempDir()
	profile := Profile{Dir: filepath.Join(base, "current"), LegacyDir: filepath.Join(base, "legacy")}
	require.NoError(t, os.Mkdir(profile.LegacyDir, 0o700))
	lock, err := profile.TryAcquireLock()
	require.NoError(t, err)
	defer lock.Close()
	child := exec.Command(os.Args[0], "-test.run=^TestProfileLockMigrationProcesses$")
	child.Env = append(os.Environ(), "DOTNOTE_LOCK_HELPER=1", "DOTNOTE_CURRENT="+profile.Dir, "DOTNOTE_LEGACY="+profile.LegacyDir)
	stdin, err := child.StdinPipe()
	require.NoError(t, err)
	stdout, err := child.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, child.Start())
	reader := bufio.NewReader(stdout)
	line, err := reader.ReadString('\n')
	require.NoError(t, err)
	require.Equal(t, "selected\n", line)
	require.NoError(t, profile.MigrateLegacy())
	_, err = fmt.Fprintln(stdin, "continue")
	require.NoError(t, err)
	line, err = reader.ReadString('\n')
	require.NoError(t, err)
	require.Equal(t, "blocked\n", line)
	require.NoError(t, child.Wait())
	_, err = os.Stat(profile.LegacyDir)
	require.ErrorIs(t, err, os.ErrNotExist)
}
