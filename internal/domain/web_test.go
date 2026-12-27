package domain_test

import (
	"strings"
	"testing"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPageTitle(t *testing.T) {
	tests := map[string]struct{ raw, want string }{
		"when it is plain":          {"Guía [v2]", "Guía [v2]"},
		"when it has line breaks":   {"  one\r\n\ttwo\u2028three  ", "one two three"},
		"when it has controls":      {"a\x00b\x1b[31mc\u202Ed\u200Be", "ab[31mcde"},
		"when it is very long":      {strings.Repeat("é", 400), strings.Repeat("é", 300)},
		"when it keeps punctuation": {"<b> & *x*", "<b> & *x*"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := domain.NewPageTitle(tc.raw)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
	_, err := domain.NewPageTitle(" \n\x00\u200B")
	assert.ErrorIs(t, err, domain.ErrPageWithoutTitle)
}

func TestParseGitHubFileLink(t *testing.T) {
	valid := map[string]struct {
		address, raw, filename string
		from, to               int
	}{
		"when it is a range":          {"https://github.com/o/r/blob/main/src/app.ts#L10-L20", "https://raw.githubusercontent.com/o/r/main/src/app.ts", "app.ts", 10, 20},
		"when the branch has slashes": {"https://github.com/o/r/blob/feat/a/b/x.go#L3", "https://raw.githubusercontent.com/o/r/feat/a/b/x.go", "x.go", 3, 3},
		"when it has columns":         {"http://GitHub.com/o/r/blob/v1/x.py?plain=1#L2C3-L4C9", "https://raw.githubusercontent.com/o/r/v1/x.py", "x.py", 2, 4},
		"when the range is reversed":  {"https://github.com/o/r/blob/main/x#L9-L2", "https://raw.githubusercontent.com/o/r/main/x", "x", 2, 9},
		"when the name is escaped":    {"https://github.com/o/r/blob/main/a%20%60b.md#L1", "https://raw.githubusercontent.com/o/r/main/a%20%60b.md", "a b.md", 1, 1},
	}
	for name, tc := range valid {
		t.Run(name, func(t *testing.T) {
			link, err := domain.ParseGitHubFileLink(tc.address)
			require.NoError(t, err)
			assert.Equal(t, tc.raw, link.RawURL())
			assert.Equal(t, tc.filename, link.Filename())
			assert.Equal(t, []int{tc.from, tc.to}, []int{link.FromLine, link.ToLine})
		})
	}
	for name, address := range map[string]string{
		"when there are no lines":    "https://github.com/o/r/blob/main/x",
		"when it is another host":    "https://github.com.evil.example/o/r/blob/main/x#L1",
		"when it has credentials":    "https://a:b@github.com/o/r/blob/main/x#L1",
		"when it has a port":         "https://github.com:444/o/r/blob/main/x#L1",
		"when it climbs":             "https://github.com/o/r/blob/main/../../x#L1",
		"when it climbs encoded":     "https://github.com/o/r/blob/main/%2e%2e/x#L1",
		"when it is not a file":      "https://github.com/o/r/issues/1#L1",
		"when the scheme is another": "ftp://github.com/o/r/blob/main/x#L1",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := domain.ParseGitHubFileLink(address)
			assert.ErrorIs(t, err, domain.ErrInvalidFileLink)
		})
	}
}

func TestGitHubSnippet(t *testing.T) {
	file := []byte("\uFEFFone\r\ntwo ``` x\r\n````\r\nfour\r\n")
	link := func(from, to int) domain.GitHubFileLink {
		return domain.GitHubFileLink{RefPath: "main/x.md", FromLine: from, ToLine: to}
	}

	got, err := link(2, 4).Snippet(file)
	require.NoError(t, err)
	assert.Equal(t, domain.CodeSnippet{Code: "two ``` x\n````\nfour", Fence: "`````", Filename: "x.md", FirstLine: 2}, got)

	got, err = link(1, 1).Snippet(file)
	require.NoError(t, err)
	assert.Equal(t, "```", got.Fence)

	long := []byte(strings.Repeat("x\n", 600))
	got, err = link(1, 500).Snippet(long)
	require.NoError(t, err)
	assert.Len(t, strings.Split(got.Code, "\n"), 500)

	for name, tc := range map[string]struct {
		link domain.GitHubFileLink
		file []byte
		want error
	}{
		"when it has 501 lines":      {link(1, 501), long, domain.ErrSnippetRange},
		"when it goes past the end":  {link(3, 5), file, domain.ErrSnippetRange},
		"when it starts at zero":     {link(0, 1), file, domain.ErrSnippetRange},
		"when the file is empty":     {link(1, 1), nil, domain.ErrSnippetRange},
		"when the file is binary":    {link(1, 1), []byte{'a', 0, 'b'}, domain.ErrSnippetNotText},
		"when it is not valid UTF-8": {link(1, 1), []byte{0xff, 0xfe}, domain.ErrSnippetNotText},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := tc.link.Snippet(tc.file)
			assert.ErrorIs(t, err, tc.want)
		})
	}
}
