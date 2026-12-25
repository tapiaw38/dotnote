package config

import "path/filepath"

const hasLegacyProfile = false

func configBase(getenv func(string) string, home string) (string, error) {
	if base := getenv("AppData"); base != "" {
		return base, nil
	}
	if home == "" {
		return "", errNoHome
	}
	return filepath.Join(home, "AppData", "Roaming"), nil
}
