package codeeditor

import (
	"path/filepath"
	"strings"
)

func samePath(left, right string) bool {
	return right != "" && strings.EqualFold(filepath.Clean(left), filepath.Clean(right))
}
