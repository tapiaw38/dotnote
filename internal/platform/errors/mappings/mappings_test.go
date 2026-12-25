package mappings_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCodesAreUniqueAndWellFormed(t *testing.T) {
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)
	format := regexp.MustCompile(`^[a-z-]+:[a-z-]+$`)
	seen := map[string]string{}
	for _, path := range files {
		parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		require.NoError(t, err)
		ast.Inspect(parsed, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			name, ok := call.Fun.(*ast.Ident)
			if !ok || name.Name != "define" {
				return true
			}
			action, ok := call.Args[0].(*ast.BasicLit)
			if !ok {
				return true
			}
			value, err := strconv.Unquote(action.Value)
			require.NoError(t, err)
			assert.Regexp(t, format, value)
			code := value + ":" + call.Args[1].(*ast.Ident).Name
			assert.Empty(t, seen[code], "%s is defined twice", code)
			seen[code] = path
			return true
		})
	}
	assert.NotEmpty(t, seen)
}
