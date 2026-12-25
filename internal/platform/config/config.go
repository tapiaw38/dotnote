package config

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Profile struct {
	Dir       string
	LegacyDir string
}

func Resolve(args []string) (Profile, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Profile{}, fmt.Errorf("resolve home directory: %w", err)
	}
	return resolve(args, os.Getenv, home, "")
}

var errNoHome = errors.New("home directory is unavailable")

func resolve(args []string, getenv func(string) string, home, cwd string) (Profile, error) {
	var requested string
	for i := 0; i < len(args); i++ {
		if args[i] != "--user-data-dir" {
			return Profile{}, fmt.Errorf("unknown argument %q", args[i])
		}
		if requested != "" {
			return Profile{}, errors.New("--user-data-dir may be specified only once")
		}
		i++
		if i >= len(args) || args[i] == "" || args[i] == "--user-data-dir" {
			return Profile{}, errors.New("--user-data-dir requires a path")
		}
		requested = args[i]
	}

	defaultProfile := requested == ""
	if defaultProfile {
		base, err := configBase(getenv, home)
		if err != nil {
			return Profile{}, err
		}
		requested = filepath.Join(base, "Dotnote")
	}
	if !filepath.IsAbs(requested) {
		if cwd == "" {
			var err error
			cwd, err = os.Getwd()
			if err != nil {
				return Profile{}, fmt.Errorf("resolve working directory: %w", err)
			}
		}
		requested = filepath.Join(cwd, requested)
	}
	absolute, err := filepath.Abs(filepath.Clean(requested))
	if err != nil {
		return Profile{}, fmt.Errorf("resolve profile path: %w", err)
	}
	profile := Profile{Dir: absolute}
	if defaultProfile && hasLegacyProfile {
		profile.LegacyDir = filepath.Join(filepath.Dir(absolute), "Margen")
	}
	return profile, nil
}

var renameProfile = os.Rename

func (p *Profile) MigrateLegacy() error {
	if p.LegacyDir == "" {
		return nil
	}
	if _, err := os.Stat(p.Dir); err == nil {
		return nil
	}
	if _, err := os.Stat(p.LegacyDir); err != nil {
		return nil
	}
	if err := renameProfile(p.LegacyDir, p.Dir); err != nil {
		p.Dir = p.LegacyDir
		return nil
	}
	return nil
}

func (p Profile) InstanceID() string {
	digest := sha256.Sum256([]byte(filepath.Clean(p.Dir)))
	return "dotnote-" + hex.EncodeToString(digest[:])
}
