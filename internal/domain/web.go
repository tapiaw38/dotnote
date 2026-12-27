package domain

import (
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MaxSnippetLines    = 500
	maxPageTitleLength = 300
	rawContentBase     = "https://raw.githubusercontent.com"
)

var (
	lineFragment = regexp.MustCompile(`^L(\d{1,9})(?:C\d{1,9})?(?:-L(\d{1,9})(?:C\d{1,9})?)?$`)
	gitHubName   = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
	backtickRun  = regexp.MustCompile("`+")
)

type (
	GitHubFileLink struct {
		Owner    string
		Repo     string
		RefPath  string
		FromLine int
		ToLine   int
	}

	CodeSnippet struct {
		Code      string
		Fence     string
		Filename  string
		FirstLine int
	}
)

func NewPageTitle(raw string) (string, error) {
	visible := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == utf8.RuneError {
			return -1
		}
		return r
	}, raw)
	title := strings.Join(strings.Fields(visible), " ")
	if runes := []rune(title); len(runes) > maxPageTitleLength {
		title = strings.TrimSpace(string(runes[:maxPageTitleLength]))
	}
	if title == "" {
		return "", ErrPageWithoutTitle
	}
	return title, nil
}

func ParseGitHubFileLink(address string) (GitHubFileLink, error) {
	parsed, err := url.Parse(address)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") ||
		!strings.EqualFold(parsed.Host, "github.com") || parsed.User != nil {
		return GitHubFileLink{}, ErrInvalidFileLink
	}
	segments := strings.Split(strings.TrimPrefix(parsed.EscapedPath(), "/"), "/")
	if len(segments) < 5 || segments[2] != "blob" ||
		!gitHubName.MatchString(segments[0]) || !gitHubName.MatchString(segments[1]) {
		return GitHubFileLink{}, ErrInvalidFileLink
	}
	for _, segment := range append([]string{segments[0], segments[1]}, segments[3:]...) {
		decoded, err := url.PathUnescape(segment)
		if err != nil || decoded == "" || decoded == "." || decoded == ".." {
			return GitHubFileLink{}, ErrInvalidFileLink
		}
	}
	match := lineFragment.FindStringSubmatch(parsed.Fragment)
	if match == nil {
		return GitHubFileLink{}, ErrInvalidFileLink
	}
	from, _ := strconv.Atoi(match[1])
	to := from
	if match[2] != "" {
		to, _ = strconv.Atoi(match[2])
	}
	if from > to {
		from, to = to, from
	}
	return GitHubFileLink{Owner: segments[0], Repo: segments[1], RefPath: strings.Join(segments[3:], "/"), FromLine: from, ToLine: to}, nil
}

func (l GitHubFileLink) RawURL() string {
	return rawContentBase + "/" + l.Owner + "/" + l.Repo + "/" + l.RefPath
}

func (l GitHubFileLink) Filename() string {
	name, err := url.PathUnescape(path.Base(l.RefPath))
	if err != nil {
		return ""
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == '`' {
			return -1
		}
		return r
	}, name)
}

func (l GitHubFileLink) Validate() error {
	if l.FromLine < 1 || l.ToLine-l.FromLine >= MaxSnippetLines {
		return ErrSnippetRange
	}
	return nil
}

func (l GitHubFileLink) Snippet(file []byte) (CodeSnippet, error) {
	if !utf8.Valid(file) || strings.IndexByte(string(file), 0) >= 0 {
		return CodeSnippet{}, ErrSnippetNotText
	}
	text := strings.ReplaceAll(strings.ReplaceAll(string(file), "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(strings.TrimSuffix(strings.TrimPrefix(text, "\uFEFF"), "\n"), "\n")
	if err := l.Validate(); err != nil {
		return CodeSnippet{}, err
	}
	if len(file) == 0 || l.ToLine > len(lines) {
		return CodeSnippet{}, ErrSnippetRange
	}
	code := strings.Join(lines[l.FromLine-1:l.ToLine], "\n")
	fence := 3
	for _, run := range backtickRun.FindAllString(code, -1) {
		fence = max(fence, len(run)+1)
	}
	return CodeSnippet{Code: code, Fence: strings.Repeat("`", fence), Filename: l.Filename(), FirstLine: l.FromLine}, nil
}
