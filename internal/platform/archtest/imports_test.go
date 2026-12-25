package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func imports(t *testing.T, root string, includeTests bool) map[string][]string {
	t.Helper()
	found := map[string][]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || !includeTests && strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			value, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			found[value] = append(found[value], path)
		}
		return nil
	})
	require.NoError(t, err)
	return found
}

func TestDomainDependsOnlyOnPureStandardLibrary(t *testing.T) {
	disallowedStd := map[string]bool{
		"database/sql":  true,
		"encoding/json": true,
		"net":           true,
		"net/http":      true,
		"os":            true,
		"path/filepath": true,
	}
	for imported, files := range imports(t, "../../domain", false) {
		standard := !strings.Contains(strings.Split(imported, "/")[0], ".") && !strings.HasPrefix(imported, "dotnote/")
		assert.True(t, standard && !disallowedStd[imported], "%s imports %s", files, imported)
	}
}

func TestDomainAndUsecasesContainOnlyGoFiles(t *testing.T) {
	for _, root := range []string{"../../domain", "../../usecases"} {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			assert.True(t, strings.HasSuffix(path, ".go"), "non-Go file in domain/usecases: %s", path)
			return nil
		})
		require.NoError(t, err)
	}
}

func TestDomainHasNoSerializationTags(t *testing.T) {
	err := filepath.WalkDir("../../domain", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			field, ok := node.(*ast.Field)
			if ok && field.Tag != nil {
				assert.Fail(t, "serialization tag in domain", "%s has tag %s", path, field.Tag.Value)
			}
			return true
		})
		return nil
	})
	require.NoError(t, err)
}

func TestDatasourcesDoNotDependOnUsecases(t *testing.T) {
	for imported, files := range imports(t, "../../adapters/datasources", false) {
		assert.False(t, strings.HasPrefix(imported, "dotnote/internal/usecases"), "%s imports %s", files, imported)
	}
}

func TestUsecasesLeaveInfrastructureToAdapters(t *testing.T) {
	forbidden := map[string][]string{
		"net":  {"Dial", "DialTimeout", "Dialer", "Listen", "ListenUnix"},
		"http": {"Client", "NewRequest", "NewRequestWithContext"},
		"os":   {"ReadFile", "WriteFile", "Open", "OpenFile", "Create", "Mkdir", "MkdirAll", "MkdirTemp", "Remove", "RemoveAll", "Rename", "Stat", "Lstat"},
	}
	err := filepath.WalkDir("../../usecases", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if name, ok := selector.X.(*ast.Ident); ok {
				assert.False(t, slices.Contains(forbidden[name.Name], selector.Sel.Name), "%s uses %s.%s", path, name.Name, selector.Sel.Name)
			}
			return true
		})
		return nil
	})
	require.NoError(t, err)
}
