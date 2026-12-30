package domain

import (
	"errors"
	"strings"
)

var ErrInvalidCodeLink = errors.New("invalid code link")

type CodeLink struct {
	Path string
	Line int
}

func (link CodeLink) Validate() error {
	if link.Path == "" || link.Line < 0 || strings.HasPrefix(link.Path, "/") || strings.HasPrefix(link.Path, `\\`) || protocolPath(link.Path) {
		return ErrInvalidCodeLink
	}
	if len(link.Path) >= 2 && ((link.Path[0] >= 'A' && link.Path[0] <= 'Z') || (link.Path[0] >= 'a' && link.Path[0] <= 'z')) && link.Path[1] == ':' {
		return ErrInvalidCodeLink
	}
	for _, part := range strings.Split(link.Path, "/") {
		if part == ".." || strings.Contains(part, `\`) {
			return ErrInvalidCodeLink
		}
	}
	return nil
}

func protocolPath(path string) bool {
	lower := strings.ToLower(path)
	for _, scheme := range []string{"http:", "https:", "dotnote:", "file:", "mailto:", "ftp:", "data:", "javascript:"} {
		if strings.HasPrefix(lower, scheme) {
			return true
		}
	}
	return strings.Contains(path, "://")
}
