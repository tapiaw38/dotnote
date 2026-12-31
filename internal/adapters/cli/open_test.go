package cli_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"dotnote/internal/adapters/cli"
	"dotnote/internal/adapters/datasources/terminalsettings"
	"dotnote/internal/adapters/integrations/commandclient"
	"dotnote/internal/platform/config"
	"dotnote/internal/platform/notelink"
	"github.com/stretchr/testify/require"
)

func TestExtractOpenDoesNotTreatReferenceAsOption(t *testing.T) {
	cases := map[string]struct {
		args      []string
		reference string
		profile   []string
	}{
		"scheme":           {args: []string{"--user-data-dir", "profile", "DOTNOTE://01234567-89AB-CDEF-0123-456789ABCDEF/"}, reference: "DOTNOTE://01234567-89AB-CDEF-0123-456789ABCDEF/", profile: []string{"--user-data-dir", "profile"}},
		"option reference": {args: []string{"open", "--version"}, reference: "--version"},
		"profile after":    {args: []string{"open", "title", "--user-data-dir", "profile"}, reference: "title", profile: []string{"--user-data-dir", "profile"}},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			got, handled, err := cli.ExtractOpen(test.args)
			require.NoError(t, err)
			require.True(t, handled)
			require.Equal(t, test.reference, got.Reference)
			require.Equal(t, test.profile, got.ProfileArgs)
		})
	}
}

func TestExtractOpenRejectsArgumentsAfterAnAddress(t *testing.T) {
	address := "dotnote:01234567-89ab-cdef-0123-456789abcdef"
	cases := map[string][]string{
		"profile option":        {address, "--user-data-dir", "profile"},
		"profile with equals":   {address, "--user-data-dir=profile"},
		"incomplete option":     {address, "--user-data-dir"},
		"second address":        {address, address},
		"launch flag":           {address, "--quick-note"},
		"empty argument":        {address, ""},
		"malformed address":     {"DOTNOTE:x", "--user-data-dir", "profile"},
		"trusted profile first": {"--user-data-dir", "trusted", address, "--user-data-dir", "other"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			got, handled, err := cli.ExtractOpen(args)
			require.Error(t, err)
			require.True(t, handled, "the arguments never reach the regular launch parser")
			require.Empty(t, got)
		})
	}
}

func TestOpenTitleResolvesWithAppOpenAndClosed(t *testing.T) {
	root := t.TempDir()
	profilePath := filepath.Join(root, "profile")
	initializedProfile(t, profilePath)
	profile := config.Profile{Dir: profilePath}
	created := call(t, root, profilePath, commandclient.Request{Action: "create", Title: "Open from terminal"})
	id := createdID(t, created)

	closed, err := cli.ResolveOpen(context.Background(), profile, "Open from terminal")
	require.NoError(t, err)
	require.Equal(t, "dotnote:"+id, closed)

	server := startHelper(t, "server", root, profilePath)
	ready(t, server)
	opened, err := cli.ResolveOpen(context.Background(), profile, "Open from terminal")
	require.NoError(t, err)
	require.Equal(t, closed, opened)
	stop(t, server)
}

func TestOpenTitlePermissionAndShortID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile")
	initializedProfile(t, path)
	profile := config.Profile{Dir: path}
	response, err := cli.NewExecutor(profile).Call(context.Background(), commandclient.Request{Action: "create", Title: "Secret title"})
	require.NoError(t, err)
	require.Empty(t, response.Error)
	id := createdID(t, response)
	link, err := cli.ResolveOpen(context.Background(), profile, id[:8])
	require.NoError(t, err)
	require.Equal(t, "dotnote:"+id, link)
	require.NoError(t, terminalsettings.New(path).Save(false))
	_, existingErr := cli.ResolveOpen(context.Background(), profile, "Secret title")
	_, missingErr := cli.ResolveOpen(context.Background(), profile, "Missing title")
	require.Error(t, existingErr)
	require.Error(t, missingErr)
	require.Equal(t, existingErr.Error(), missingErr.Error())
}

func TestOpenFullIDRequiresNoProfileOrPermission(t *testing.T) {
	profile := config.Profile{Dir: t.TempDir() + "/missing"}
	id := "01234567-89ab-cdef-0123-456789abcdef"
	for _, reference := range []string{id, "DOTNOTE://" + strings.ToUpper(id) + "/"} {
		link, err := cli.ResolveOpen(context.Background(), profile, reference)
		require.NoError(t, err)
		require.Equal(t, "dotnote:"+id, link)
	}
	link, err := cli.ResolveOpen(context.Background(), profile, "dotnote:"+strings.Repeat("x", notelink.MaxBytes))
	require.NoError(t, err)
	require.Equal(t, cli.InvalidNoteLink, link)
	_, err = cli.ResolveOpen(context.Background(), profile, "title")
	require.Error(t, err)
}
