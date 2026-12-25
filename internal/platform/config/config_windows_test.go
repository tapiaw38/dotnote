package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolve(t *testing.T) {
	tests := map[string]struct {
		args []string
		env  map[string]string
		home string
		want string
		bad  bool
	}{
		"when AppData is set":               {env: map[string]string{"AppData": `C:\Users\test\AppData\Roaming`}, home: `C:\Users\test`, want: `C:\Users\test\AppData\Roaming\Dotnote`},
		"when AppData is missing":           {home: `C:\Users\test`, want: `C:\Users\test\AppData\Roaming\Dotnote`},
		"when XDG is set it is ignored":     {env: map[string]string{"XDG_CONFIG_HOME": `C:\xdg`}, home: `C:\Users\test`, want: `C:\Users\test\AppData\Roaming\Dotnote`},
		"when a profile is given":           {args: []string{"--user-data-dir", `C:\Temp\profile`}, home: `C:\Users\test`, want: `C:\Temp\profile`},
		"when the profile is relative":      {args: []string{"--user-data-dir", "qa"}, home: `C:\Users\test`, want: `C:\work\qa`},
		"when the path is missing":          {args: []string{"--user-data-dir"}, bad: true},
		"when the argument is unknown":      {args: []string{"--other"}, bad: true},
		"when the profile is repeated":      {args: []string{"--user-data-dir", `C:\a`, "--user-data-dir", `C:\b`}, bad: true},
		"when there is no home nor AppData": {bad: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			profile, err := resolve(tc.args, func(key string) string { return tc.env[key] }, tc.home, `C:\work`)
			if tc.bad {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, profile.Dir)
		})
	}
}

func TestWindowsNeverAdoptsAMargenFolder(t *testing.T) {
	profile, err := resolve(nil, func(string) string { return t.TempDir() }, "", `C:\work`)

	require.NoError(t, err)
	assert.Empty(t, profile.LegacyDir)
}
