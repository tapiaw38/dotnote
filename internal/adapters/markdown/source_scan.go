package markdown

import "github.com/yuin/goldmark/ast"

func inlineImageEnd(source []byte, start int) (int, bool) {
	if start < 0 || start+2 > len(source) || source[start] != '!' || source[start+1] != '[' {
		return 0, false
	}
	i := start + 2
	if !closeLabel(source, &i) || i >= len(source) || source[i] != '(' {
		return 0, false
	}
	i++
	skipInlineSpace(source, &i)
	if !readDestination(source, &i) {
		return 0, false
	}
	skipInlineSpace(source, &i)
	if i < len(source) && (source[i] == '"' || source[i] == '\'' || source[i] == '(') {
		if !readTitle(source, &i) {
			return 0, false
		}
		skipInlineSpace(source, &i)
	}
	if i >= len(source) || source[i] != ')' {
		return 0, false
	}
	return i + 1, true
}

func fenceOpening(source []byte, block *ast.FencedCodeBlock) (int, int, bool) {
	if block.Info == nil {
		return 0, 0, false
	}
	infoStart := block.Info.Segment.Start
	if infoStart < 1 || infoStart > len(source) {
		return 0, 0, false
	}
	markEnd := infoStart
	for markEnd > 0 && (source[markEnd-1] == ' ' || source[markEnd-1] == '\t') {
		markEnd--
	}
	if markEnd == 0 {
		return 0, 0, false
	}
	mark := source[markEnd-1]
	if mark != '`' && mark != '~' {
		return 0, 0, false
	}
	start := markEnd
	for start > 0 && source[start-1] == mark {
		start--
	}
	if markEnd-start < 3 {
		return 0, 0, false
	}
	end := infoStart
	for end < len(source) && source[end] != '\n' {
		end++
	}
	return start, end, true
}

func closeLabel(source []byte, i *int) bool {
	depth := 1
	for *i < len(source) {
		if source[*i] == '\\' && *i+1 < len(source) {
			*i += 2
			continue
		}
		switch source[*i] {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				*i++
				return true
			}
		}
		*i++
	}
	return false
}

func readDestination(source []byte, i *int) bool {
	if *i < len(source) && source[*i] == '<' {
		*i++
		for *i < len(source) {
			if source[*i] == '\\' && *i+1 < len(source) {
				*i += 2
				continue
			}
			if source[*i] == '>' {
				*i++
				return true
			}
			if source[*i] == '<' || source[*i] == '\n' {
				return false
			}
			*i++
		}
		return false
	}
	depth := 0
	start := *i
	for *i < len(source) {
		c := source[*i]
		if c == '\\' && *i+1 < len(source) {
			*i += 2
			continue
		}
		if c == ' ' || c == '\t' || c == '\n' || c == ')' && depth == 0 {
			break
		}
		if c < 0x20 {
			return false
		}
		if c == '(' {
			depth++
		} else if c == ')' {
			depth--
		}
		*i++
	}
	return depth == 0 && (*i > start || *i < len(source) && source[*i] == ')')
}

func readTitle(source []byte, i *int) bool {
	opener := source[*i]
	closer := opener
	if opener == '(' {
		closer = ')'
	}
	*i++
	for *i < len(source) {
		if source[*i] == '\\' && *i+1 < len(source) {
			*i += 2
			continue
		}
		if source[*i] == closer {
			*i++
			return true
		}
		if opener == '(' && source[*i] == '(' {
			return false
		}
		*i++
	}
	return false
}

func skipInlineSpace(source []byte, i *int) {
	for *i < len(source) && (source[*i] == ' ' || source[*i] == '\t' || source[*i] == '\n') {
		*i++
	}
}
