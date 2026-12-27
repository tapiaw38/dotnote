package attachments

import (
	"strings"

	markdownadapter "dotnote/internal/adapters/markdown"
)

func (s *Store) ReferenceName(source, id string) (string, bool) {
	for _, item := range markdownadapter.AttachmentRanges(source) {
		if item.ID != id {
			continue
		}
		close := strings.LastIndex(source[:item.Start], "](")
		if close < 0 {
			continue
		}
		open := close - 1
		for open >= 0 {
			if source[open] == '[' && !escapedAt(source, open) {
				break
			}
			open--
		}
		if open < 0 {
			continue
		}
		label := source[open+1 : close]
		var name strings.Builder
		for i := 0; i < len(label); i++ {
			if label[i] == '\\' && i+1 < len(label) {
				i++
			}
			name.WriteByte(label[i])
		}
		return cleanName(name.String()), true
	}
	return "", false
}

func escapedAt(source string, index int) bool {
	count := 0
	for index--; index >= 0 && source[index] == '\\'; index-- {
		count++
	}
	return count%2 == 1
}
