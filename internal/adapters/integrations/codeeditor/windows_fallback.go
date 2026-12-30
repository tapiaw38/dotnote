package codeeditor

import (
	"os"
	"path/filepath"
	"strings"
)

func verifiedWindowsFallback(name, launcher string) (string, error) {
	base := strings.TrimSuffix(name, filepath.Ext(name))
	bin := filepath.Dir(launcher)
	if !strings.EqualFold(filepath.Base(bin), "bin") || !strings.EqualFold(filepath.Base(launcher), base+".cmd") || !regularFile(launcher) {
		return "", ErrEditorConfiguration
	}
	root := filepath.Dir(bin)
	executable := "Code.exe"
	if strings.EqualFold(base, "cursor") {
		executable = "Cursor.exe"
	}
	program := filepath.Join(root, executable)
	manifest := filepath.Join(root, "resources", "app", "package.json")
	if !regularFile(program) || !regularFile(manifest) {
		return "", ErrEditorConfiguration
	}
	return program, nil
}

func regularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
