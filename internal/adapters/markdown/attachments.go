package markdown

import (
	"regexp"
	"strings"
)

type AttachmentRange struct {
	ID    string
	Start int
	End   int
}

var attachmentLink = regexp.MustCompile(`!?\[((?:\\.|[^\]])*)\]\(\s*<?dotnote-asset:([a-f0-9]{64}\.[a-z0-9]{1,10})>?\s*\)`)

func AttachmentRanges(source string) []AttachmentRange {
	visible := []byte(source)
	maskCode(visible)
	matches := attachmentLink.FindAllSubmatchIndex(visible, -1)
	ranges := make([]AttachmentRange, 0, len(matches))
	for _, match := range matches {
		start := match[0] + bytesIndex(visible[match[0]:match[1]], []byte("dotnote-asset:"))
		id := string(visible[match[4]:match[5]])
		ranges = append(ranges, AttachmentRange{ID: id, Start: start, End: start + len("dotnote-asset:") + len(id)})
	}
	return ranges
}
func RewriteAttachmentURLs(source string, resolve func(string) (string, error)) (string, error) {
	ranges := AttachmentRanges(source)
	for i := len(ranges) - 1; i >= 0; i-- {
		replacement, err := resolve(ranges[i].ID)
		if err != nil {
			return "", err
		}
		source = source[:ranges[i].Start] + replacement + source[ranges[i].End:]
	}
	return source, nil
}
func bytesIndex(source, sub []byte) int { return strings.Index(string(source), string(sub)) }
func maskCode(source []byte) {
	inFence := byte(0)
	fenceSize := 0
	lineStart := 0
	for lineStart < len(source) {
		lineEnd := lineStart
		for lineEnd < len(source) && source[lineEnd] != '\n' {
			lineEnd++
		}
		content := source[lineStart:lineEnd]
		trim := content
		spaces := 0
		for spaces < len(trim) && trim[spaces] == ' ' && spaces < 4 {
			spaces++
		}
		if spaces <= 3 {
			trim = trim[spaces:]
		} else {
			trim = nil
		}
		run := 0
		mark := byte(0)
		if len(trim) > 0 && (trim[0] == '`' || trim[0] == '~') {
			mark = trim[0]
			for run < len(trim) && trim[run] == mark {
				run++
			}
		}
		if inFence != 0 {
			closeFence := mark == inFence && run >= fenceSize && strings.TrimSpace(string(trim[run:])) == ""
			for i := lineStart; i < lineEnd; i++ {
				source[i] = ' '
			}
			if closeFence {
				inFence = 0
				fenceSize = 0
			}
		} else if run >= 3 {
			inFence = mark
			fenceSize = run
			for i := lineStart; i < lineEnd; i++ {
				source[i] = ' '
			}
		}
		lineStart = lineEnd + 1
	}
	for i := 0; i < len(source); {
		if source[i] != '`' {
			i++
			continue
		}
		start := i
		for i < len(source) && source[i] == '`' {
			i++
		}
		size := i - start
		found := -1
		for j := i; j < len(source); {
			if source[j] != '`' {
				j++
				continue
			}
			end := j
			for end < len(source) && source[end] == '`' {
				end++
			}
			if end-j == size {
				found = end
				break
			}
			j = end
		}
		if found >= 0 {
			for j := start; j < found; j++ {
				if source[j] != '\n' {
					source[j] = ' '
				}
			}
			i = found
		}
	}
}
