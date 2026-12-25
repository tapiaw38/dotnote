//go:build !bindings

package main

import (
	"bytes"
	"reflect"
	"testing"

	"dotnote/internal/platform/version"

	"github.com/stretchr/testify/assert"
)

func TestParseLaunchArgsForwardsGlobalFlags(t *testing.T) {
	args, capture := parseLaunchArgs([]string{"--quick-note", "--toggle-window", "--user-data-dir", "/tmp/dotnote-profile"})
	if capture {
		t.Fatal("capture should be off")
	}
	want := []string{"--user-data-dir", "/tmp/dotnote-profile"}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("remaining args = %v, want %v", args, want)
	}
	_, capture = parseLaunchArgs([]string{"--capture", "--user-data-dir", "/tmp/dotnote-profile"})
	if !capture {
		t.Fatal("capture flag was not detected")
	}
}

func TestPrintVersion(t *testing.T) {
	previous := version.Version
	version.Version = "1.2.3"
	t.Cleanup(func() { version.Version = previous })
	tests := map[string]struct {
		args    []string
		printed bool
		output  string
	}{
		"when asked for the version": {args: []string{"--version"}, printed: true, output: "1.2.3\n"},
		"when asked with a profile":  {args: []string{"--user-data-dir", "/tmp/dotnote-profile", "--version"}, printed: true, output: "1.2.3\n"},
		"when starting the app":      {args: []string{"--quick-note"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			assert.Equal(t, tc.printed, printVersion(tc.args, &out))
			assert.Equal(t, tc.output, out.String())
		})
	}
}
