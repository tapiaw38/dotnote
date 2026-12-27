package webpage

import (
	"context"
	"io"
	"mime"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

func (c *client) Title(ctx context.Context, address string) (string, error) {
	response, err := c.get(ctx, address, "text/html, application/xhtml+xml")
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	contentType := response.Header.Get("Content-Type")
	media, _, err := mime.ParseMediaType(contentType)
	if err == nil && media != "text/html" && media != "application/xhtml+xml" {
		return "", nil
	}
	decoded, err := charset.NewReader(io.LimitReader(response.Body, maxBytes), contentType)
	if err != nil {
		return "", ErrUnreachable
	}
	title := documentTitle(decoded)
	if ctx.Err() != nil {
		return "", ErrUnreachable
	}
	return title, nil
}

func documentTitle(source io.Reader) string {
	tokens := html.NewTokenizer(source)
	drawings := 0
	for {
		switch tokens.Next() {
		case html.ErrorToken:
			return ""
		case html.StartTagToken:
			switch name, _ := tokens.TagName(); string(name) {
			case "svg":
				drawings++
			case "title":
				if drawings == 0 {
					return textUntilClose(tokens)
				}
			}
		case html.EndTagToken:
			if name, _ := tokens.TagName(); string(name) == "svg" && drawings > 0 {
				drawings--
			}
		}
	}
}

func textUntilClose(tokens *html.Tokenizer) string {
	var title strings.Builder
	for tokens.Next() == html.TextToken {
		title.Write(tokens.Text())
	}
	return title.String()
}
