package markdown

import (
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

type flatFootnoteParser struct{ parser.BlockParser }

func (p flatFootnoteParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	for node := parent; node != nil; node = node.Parent() {
		if node.Kind() == extast.KindFootnote {
			return nil, parser.NoChildren
		}
	}
	return p.BlockParser.Open(parent, reader, pc)
}

func footnoteRenderer() util.PrioritizedValue {
	return util.Prioritized(extension.NewFootnoteHTMLRenderer(extension.WithFootnoteIDPrefix("dn-")), 500)
}
