package markdown

import (
	"regexp"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

var (
	bareURL      = regexp.MustCompile("^https?://[\\p{L}\\p{N}\\[][^\\s<\"`]*")
	neverMatches = regexp.MustCompile(`[^\s\S]`)
)

type bareLinkParser struct{ parser.InlineParser }

func newBareLinkParser() parser.InlineParser {
	return bareLinkParser{extension.NewLinkifyParser(
		extension.WithLinkifyAllowedProtocols([]string{"http:", "https:"}),
		extension.WithLinkifyURLRegexp(bareURL),
		extension.WithLinkifyWWWRegexp(neverMatches),
		extension.WithLinkifyEmailRegexp(neverMatches),
	)}
}

func (p bareLinkParser) Parse(parent ast.Node, reader text.Reader, pc parser.Context) ast.Node {
	auto, ok := p.InlineParser.Parse(parent, reader, pc).(*ast.AutoLink)
	if !ok {
		return nil
	}
	label := ast.NewString(auto.Label(reader.Source()))
	label.SetRaw(true)
	link := ast.NewLink()
	link.Destination = auto.URL(reader.Source())
	link.AppendChild(link, label)
	return link
}
