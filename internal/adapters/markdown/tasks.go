package markdown

import (
	"regexp"

	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var taskMarker = regexp.MustCompile(`^\[([ xX])\][ \t]+`)

type taskParser struct{}

func (taskParser) Trigger() []byte { return []byte{'['} }

func (taskParser) Parse(parent ast.Node, reader text.Reader, _ parser.Context) ast.Node {
	if parent.Parent() == nil || parent.Parent().FirstChild() != parent || parent.HasChildren() {
		return nil
	}
	if _, ok := parent.Parent().(*ast.ListItem); !ok {
		return nil
	}
	line, _ := reader.PeekLine()
	m := taskMarker.FindSubmatchIndex(line)
	if m == nil {
		return nil
	}
	value := line[m[2]]
	reader.Advance(m[1])
	return extast.NewTaskCheckBox(value == 'x' || value == 'X')
}

func (taskParser) CloseBlock(ast.Node, parser.Context) {}

type taskDone struct{ ast.BaseInline }

var kindTaskDone = ast.NewNodeKind("DotnoteTaskDone")

func (*taskDone) Kind() ast.NodeKind { return kindTaskDone }

func (n *taskDone) Dump(s []byte, l int) { ast.DumpHelper(n, s, l, nil, nil) }

type taskTransformer struct{}

func (taskTransformer) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	var boxes []*extast.TaskCheckBox
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if b, ok := n.(*extast.TaskCheckBox); ok && entering && b.IsChecked {
			boxes = append(boxes, b)
		}
		return ast.WalkContinue, nil
	})
	for _, box := range boxes {
		parent := box.Parent()
		wrap := &taskDone{}
		for c := box.NextSibling(); c != nil; c = box.NextSibling() {
			parent.RemoveChild(parent, c)
			wrap.AppendChild(wrap, c)
		}
		parent.AppendChild(parent, wrap)
	}
}

func renderCheckbox(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	if n.(*extast.TaskCheckBox).IsChecked {
		_, _ = w.WriteString(`<input type="checkbox" class="md-task-check" disabled aria-label="Completed task" checked> `)
	} else {
		_, _ = w.WriteString(`<input type="checkbox" class="md-task-check" disabled aria-label="Incomplete task"> `)
	}
	return ast.WalkContinue, nil
}

func renderTaskDone(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		_, _ = w.WriteString(`<span class="md-task-done">`)
	} else {
		_, _ = w.WriteString("</span>")
	}
	return ast.WalkContinue, nil
}
