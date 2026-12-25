package foldersync

import (
	"os"
	"strings"
)

func (s *Store) SystemFolders() []string {
	folders := []string{}
	for _, variable := range []string{"SystemRoot", "ProgramFiles", "ProgramFiles(x86)", "ProgramW6432", "ProgramData"} {
		if folder := os.Getenv(variable); folder != "" {
			folders = append(folders, folder)
		}
	}
	return folders
}

func (s *Store) PathKey(rel string) string { return strings.ToLower(rel) }
