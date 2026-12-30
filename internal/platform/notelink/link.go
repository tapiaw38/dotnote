package notelink

import (
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

const MaxBytes = 8192

var pattern = regexp.MustCompile(`(?i)^dotnote:(?://)?([0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12})/?(#[\p{L}\p{N}_-]+)?$`)

type Link struct {
	ID       string
	Fragment string
}

func Parse(raw string) (Link, bool) {
	if len(raw) == 0 || len(raw) > MaxBytes {
		return Link{}, false
	}
	decoded, err := url.PathUnescape(raw)
	if err != nil || !utf8.ValidString(decoded) {
		return Link{}, false
	}
	match := pattern.FindStringSubmatch(decoded)
	if match == nil {
		return Link{}, false
	}
	return Link{ID: strings.ToLower(match[1]), Fragment: strings.TrimPrefix(match[3], "#")}, true
}

func (l Link) String() string {
	if l.Fragment == "" {
		return "dotnote:" + l.ID
	}
	return "dotnote:" + l.ID + "#" + l.Fragment
}
