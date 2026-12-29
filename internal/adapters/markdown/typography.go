package markdown

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	replCopyright = regexp.MustCompile(`(?i)\((c|tm|r)\)`)
	replEmDash    = regexp.MustCompile(`(?m)(^|[^-])---([^-]|$)`)
	replEnDashSp  = regexp.MustCompile(`(?m)(^|\s)--(\s|$)`)
	replEnDash    = regexp.MustCompile(`(?m)(^|[^-\s])--([^-\s]|$)`)
	replDots      = regexp.MustCompile(`\.{2,}`)
	replPunctDots = regexp.MustCompile(`([?!])…`)
	replPunct4    = regexp.MustCompile(`([?!]){4,}`)
	replCommas    = regexp.MustCompile(`,{2,}`)
)

func replacements(in []byte) string {
	s := string(in)
	s = replCopyright.ReplaceAllStringFunc(s, func(m string) string {
		switch strings.ToLower(m) {
		case "(c)":
			return "©"
		case "(r)":
			return "®"
		}
		return "™"
	})
	s = strings.ReplaceAll(s, "+-", "±")
	s = replDots.ReplaceAllString(s, "…")
	s = replPunctDots.ReplaceAllString(s, "$1..")
	s = replPunct4.ReplaceAllString(s, "$1$1$1")
	s = replCommas.ReplaceAllString(s, ",")
	for _, rule := range []struct {
		re  *regexp.Regexp
		out string
	}{{replEmDash, "—"}, {replEnDashSp, "–"}, {replEnDash, "–"}} {
		for {
			next := rule.re.ReplaceAllString(s, "${1}"+rule.out+"${2}")
			if next == s {
				break
			}
			s = next
		}
	}
	return s
}

func curlyLeftovers(in string) string {
	if !strings.ContainsAny(in, `"'`) {
		return in
	}
	runes := []rune(in)
	for i, r := range runes {
		if r != '"' && r != '\'' {
			continue
		}
		opening := i == 0 || unicode.IsSpace(runes[i-1])
		switch {
		case r == '"' && opening:
			runes[i] = '“'
		case r == '"':
			runes[i] = '”'
		case opening:
			runes[i] = '‘'
		default:
			runes[i] = '’'
		}
	}
	return string(runes)
}
