package config

import "path/filepath"

const hasLegacyProfile = true

func configBase(getenv func(string) string, home string) (string, error) {
	if base := getenv("XDG_CONFIG_HOME"); base != "" {
		return base, nil
	}
	if home == "" {
		return "", errNoHome
	}
	return filepath.Join(home, ".config"), nil
}
