package bootstrap_test

import (
	"bufio"
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"

	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/platform/config"
	"dotnote/internal/platform/libraryfile"
	"dotnote/internal/usecases/attachments"
	"dotnote/internal/usecases/backups"
	"dotnote/internal/usecases/capture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	ownerProfileEnv   = "DOTNOTE_TEST_OWNER_PROFILE"
	ownerOperationEnv = "DOTNOTE_TEST_OWNER_OPERATION"
	ownerReady        = "owner-ready"
	ownerWritten      = "owner-written"
	writtenTitle      = "written after an external connection"
)

type ownerOperation func(*testing.T, *bootstrap.Context, string)

var ownerOperations = map[string]ownerOperation{
	"starting a new profile": func(*testing.T, *bootstrap.Context, string) {},
	"previewing the open library as a backup": func(t *testing.T, app *bootstrap.Context, profile string) {
		_, err := app.Usecases.Backups.ReadBackup.Execute(context.Background(), backups.ReadBackupInput{Path: libraryfile.Path(profile)})
		require.NotNil(t, err)
	},
	"restoring the open library over itself": func(t *testing.T, app *bootstrap.Context, profile string) {
		_, err := app.Usecases.Backups.RestoreBackup.Execute(context.Background(), backups.RestoreBackupInput{Path: libraryfile.Path(profile)})
		require.NotNil(t, err)
	},
	"attaching the open library to a note": func(t *testing.T, app *bootstrap.Context, profile string) {
		_, err := app.Usecases.Attachments.AttachFile.Execute(context.Background(), attachments.AttachFileInput{Path: libraryfile.Path(profile)})
		require.NotNil(t, err)
	},
	"copying the library as it is before a restore": func(t *testing.T, app *bootstrap.Context, _ string) {
		data, err := app.Repositories.Library.DatabaseBytes(context.Background())
		require.NoError(t, err)
		require.NotEmpty(t, data)
	},
}

func TestLibraryOwnerProcess(t *testing.T) {
	profile := os.Getenv(ownerProfileEnv)
	if profile == "" {
		t.Skip("runs as the second process of TestWritesSurviveAnExternalConnection")
	}
	session := bootstrap.Open(config.Profile{Dir: profile})
	require.NoError(t, session.LockError)
	require.NoError(t, session.RecoveryError)
	ownerOperations[os.Getenv(ownerOperationEnv)](t, session.Context, profile)
	commands := bufio.NewReader(os.Stdin)
	fmt.Println(ownerReady)
	_, err := commands.ReadString('\n')
	require.NoError(t, err)
	_, saveErr := session.Context.Usecases.Capture.SaveQuickNote.Execute(context.Background(), capture.SaveQuickNoteInput{Title: writtenTitle, Body: writtenTitle})
	require.Nil(t, saveErr)
	fmt.Println(ownerWritten)
	_, _ = commands.ReadString('\n')
}

func TestWritesSurviveAnExternalConnection(t *testing.T) {
	for name := range ownerOperations {
		t.Run(name, func(t *testing.T) {
			profile := t.TempDir()
			owner := exec.Command(os.Args[0], "-test.run=^TestLibraryOwnerProcess$")
			owner.Env = append(os.Environ(), ownerProfileEnv+"="+profile, ownerOperationEnv+"="+name)
			commands, err := owner.StdinPipe()
			require.NoError(t, err)
			output, err := owner.StdoutPipe()
			require.NoError(t, err)
			require.NoError(t, owner.Start())
			killed := false
			kill := func() {
				if !killed {
					killed = true
					_ = owner.Process.Kill()
					_ = owner.Wait()
				}
			}
			defer kill()
			lines := bufio.NewReader(output)
			awaitLine(t, lines, ownerReady)

			assert.False(t, grantsExclusiveAccess(t, profile), "another connection got exclusive access to the library of the running app")
			assert.Zero(t, countWritten(t, profile))
			assert.FileExists(t, libraryfile.Path(profile)+"-wal", "closing the external connection removed the log of the running app")
			_, err = io.WriteString(commands, "write\n")
			require.NoError(t, err)
			awaitLine(t, lines, ownerWritten)
			assert.Equal(t, 1, countWritten(t, profile), "another connection cannot see the write")
			kill()

			assert.Equal(t, 1, countWritten(t, profile), "the write was lost when the app was killed")
		})
	}
}

func awaitLine(t *testing.T, lines *bufio.Reader, want string) {
	t.Helper()
	seen := []string{}
	for {
		line, err := lines.ReadString('\n')
		require.NoError(t, err, "owner process stopped:\n%s", strings.Join(seen, ""))
		if strings.TrimSpace(line) == want {
			return
		}
		seen = append(seen, line)
	}
}

func grantsExclusiveAccess(t *testing.T, profile string) bool {
	t.Helper()
	database, err := sql.Open("sqlite", libraryfile.Path(profile))
	require.NoError(t, err)
	database.SetMaxOpenConns(1)
	defer func() { require.NoError(t, database.Close()) }()
	_, err = database.Exec(`PRAGMA locking_mode=EXCLUSIVE`)
	require.NoError(t, err)
	var count int
	return database.QueryRow(`SELECT count(*) FROM notes`).Scan(&count) == nil
}

func countWritten(t *testing.T, profile string) int {
	t.Helper()
	database, err := sql.Open("sqlite", libraryfile.Path(profile))
	require.NoError(t, err)
	defer func() { require.NoError(t, database.Close()) }()
	var count int
	require.NoError(t, database.QueryRow(`SELECT count(*) FROM notes WHERE title=?`, writtenTitle).Scan(&count))
	return count
}
