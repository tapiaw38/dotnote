package markdown

import "unicode/utf8"

type offsetCursor struct {
	original   string
	normalized string
	origin     int
	norm       int
	utfOrigin  int
	utf16      int
}

func (c *offsetCursor) originalAt(normPos int) (int, bool) {
	if normPos < 0 || normPos > len(c.normalized) {
		return 0, false
	}
	if normPos < c.norm {
		c.origin, c.norm = 0, 0
		c.utfOrigin, c.utf16 = 0, 0
	}
	for c.norm < normPos {
		if !c.step(normPos) {
			return 0, false
		}
	}
	if c.norm != normPos {
		return 0, false
	}
	return c.origin, true
}

func (c *offsetCursor) step(normPos int) bool {
	if c.origin >= len(c.original) || c.norm >= len(c.normalized) {
		return false
	}
	switch {
	case c.original[c.origin] == '\r' && c.origin+1 < len(c.original) && c.original[c.origin+1] == '\n':
		if c.normalized[c.norm] != '\n' {
			return false
		}
		c.origin += 2
		c.norm++
	case c.original[c.origin] == '\r':
		if c.normalized[c.norm] != '\n' {
			return false
		}
		c.origin++
		c.norm++
	case c.original[c.origin] == 0:
		replaced := "\uFFFD"
		if normPos < c.norm+len(replaced) || c.norm+len(replaced) > len(c.normalized) || c.normalized[c.norm:c.norm+len(replaced)] != replaced {
			return false
		}
		c.origin++
		c.norm += len(replaced)
	default:
		if c.original[c.origin] != c.normalized[c.norm] {
			return false
		}
		c.origin++
		c.norm++
	}
	return true
}

func (c *offsetCursor) utf16At(bytePos int) (int, bool) {
	if bytePos < 0 || bytePos > len(c.original) || bytePos < len(c.original) && !utf8.RuneStart(c.original[bytePos]) {
		return 0, false
	}
	if bytePos < c.utfOrigin {
		c.utfOrigin, c.utf16 = 0, 0
	}
	for c.utfOrigin < bytePos {
		r, size := utf8.DecodeRuneInString(c.original[c.utfOrigin:])
		if r > 0xFFFF {
			c.utf16 += 2
		} else {
			c.utf16++
		}
		c.utfOrigin += size
	}
	return c.utf16, c.utfOrigin == bytePos
}
