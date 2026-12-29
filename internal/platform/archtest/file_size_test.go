package archtest

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const maxProductionFileLines = 200

var oversizedFiles = []string{
	"internal/adapters/datasources/foldersync/store.go",
	"internal/adapters/datasources/libraryformat/codec.go",
	"internal/adapters/datasources/markdownio/exporter.go",
	"internal/adapters/datasources/profilefiles/workspace_settings_json.go",
	"internal/adapters/datasources/repositories/library/import_legacy.go",
	"internal/adapters/datasources/repositories/library/migrate.go",
	"internal/adapters/datasources/repositories/library/open.go",
	"internal/adapters/datasources/repositories/library/raw.go",
	"internal/adapters/datasources/repositories/library/save.go",
	"internal/adapters/datasources/repositories/library/snapshot.go",
	"internal/adapters/globalshortcuts/service_linux.go",
	"internal/adapters/globalshortcuts/service_windows.go",
	"internal/adapters/markdown/comments.go",
	"internal/adapters/markdown/markdown.go",
	"internal/adapters/wails/app.go",
	"internal/adapters/wails/library_api.go",
	"internal/adapters/wails/library_requests.go",
	"internal/domain/preferences.go",
	"internal/domain/template.go",
	"internal/platform/search/search.go",
	"internal/usecases/agent/bridge/dispatch.go",
	"internal/usecases/agent/bridge/link.go",
	"internal/usecases/aiassistant/engine/service.go",
	"internal/usecases/backups/engine/automatic.go",
	"internal/usecases/foldersync/engine/link.go",
	"internal/usecases/foldersync/engine/relink.go",
	"internal/usecases/foldersync/engine/service.go",
	"internal/usecases/htmlexport/render.go",
	"internal/usecases/library/librarytest/service.go",
	"internal/usecases/library/operations.go",
	"internal/usecases/library/output_types.go",
}

func TestProductionGoFilesStayWithin200Lines(t *testing.T) {
	sizes := productionFileSizes(t, "../../..")
	for path, lines := range sizes {
		if !slices.Contains(oversizedFiles, path) {
			assert.LessOrEqual(t, lines, maxProductionFileLines, "%s has %d lines", path, lines)
		}
	}
	for _, path := range oversizedFiles {
		assert.Greater(t, sizes[path], maxProductionFileLines, "remove %s from oversizedFiles", path)
	}
}

func productionFileSizes(t *testing.T, root string) map[string]int {
	t.Helper()
	skipped := []string{".git", "build", "frontend", "mocks", "node_modules", "openspec"}
	sizes := map[string]int{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if slices.Contains(skipped, entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if generated(content) {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		sizes[filepath.ToSlash(relative)] = bytes.Count(content, []byte("\n"))
		return nil
	})
	require.NoError(t, err)
	return sizes
}

func generated(content []byte) bool {
	first, _, _ := bytes.Cut(content, []byte("\n"))
	return bytes.HasPrefix(first, []byte("// Code generated")) && bytes.Contains(first, []byte("DO NOT EDIT"))
}
