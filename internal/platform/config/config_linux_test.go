package config

import (
	"path/filepath"
	"testing"
)

func TestResolve(t *testing.T) {
	tests := []struct {
		name string
		args []string
		env  map[string]string
		home string
		want string
		bad  bool
	}{
		{name: "default config home", home: "/home/test", want: "/home/test/.config/Dotnote"},
		{name: "xdg config home", env: map[string]string{"XDG_CONFIG_HOME": "/tmp/config"}, home: "/home/test", want: "/tmp/config/Dotnote"},
		{name: "explicit profile", args: []string{"--user-data-dir", "/tmp/dotnote-profile"}, home: "/home/test", want: "/tmp/dotnote-profile"},
		{name: "relative explicit profile", args: []string{"--user-data-dir", "qa"}, home: "/home/test", want: "/work/qa"},
		{name: "missing profile path", args: []string{"--user-data-dir"}, home: "/home/test", bad: true},
		{name: "unknown argument", args: []string{"--other"}, home: "/home/test", bad: true},
		{name: "duplicate profile option", args: []string{"--user-data-dir", "/tmp/a", "--user-data-dir", "/tmp/b"}, home: "/home/test", bad: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			getenv := func(key string) string { return test.env[key] }
			profile, err := resolve(test.args, getenv, test.home, "/work")
			if test.bad {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if profile.Dir != filepath.Clean(test.want) {
				t.Fatalf("profile = %q, want %q", profile.Dir, test.want)
			}
		})
	}
}
