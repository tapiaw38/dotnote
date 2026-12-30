package codeeditor

import "path/filepath"

func samePath(left, right string) bool {
	return right != "" && filepath.Clean(left) == filepath.Clean(right)
}
