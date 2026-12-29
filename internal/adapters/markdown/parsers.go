package markdown

import (
	"fmt"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

type lineATXParser struct{ parser.BlockParser }

func (p lineATXParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	line, _ := reader.Position()
	node, state := p.BlockParser.Open(parent, reader, pc)
	if node != nil {
		node.SetAttributeString(attrLine, line+1)
	}
	return node, state
}

func inlineParsers() []util.PrioritizedValue {
	out := []util.PrioritizedValue{
		util.Prioritized(taskParser{}, 0),
		util.Prioritized(mathParser{}, 0),
		util.Prioritized(extension.NewFootnoteParser(), 101),
		util.Prioritized(commentParser{}, 350),
		util.Prioritized(tagParser{}, 360),
		util.Prioritized(newBareLinkParser(), 999),
	}
	for _, v := range parser.DefaultInlineParsers() {
		if fmt.Sprintf("%T", v.Value) == "*parser.rawHTMLParser" {
			continue
		}
		out = append(out, v)
	}
	return out
}

func blockParsers() []util.PrioritizedValue {
	out := []util.PrioritizedValue{
		util.Prioritized(mathBlockParser{}, 450),
		util.Prioritized(commentBlockParser{}, 850),
		util.Prioritized(flatFootnoteParser{extension.NewFootnoteBlockParser()}, 999),
	}
	for _, v := range parser.DefaultBlockParsers() {
		switch v.Priority {
		case 900:
			continue
		case 600:
			if bp, ok := v.Value.(parser.BlockParser); ok {
				v.Value = lineATXParser{bp}
			}
		}
		out = append(out, v)
	}
	return out
}
