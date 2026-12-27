package domain

import "errors"

var (
	ErrInvalidFileLink  = errors.New("not a link to lines of a GitHub file")
	ErrSnippetRange     = errors.New("the line range is out of bounds")
	ErrSnippetNotText   = errors.New("the file is not text")
	ErrPageWithoutTitle = errors.New("the page has no title")
)
