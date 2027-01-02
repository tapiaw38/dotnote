package markdown

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

type Heading struct {
	ID    string `json:"id"`
	Text  string `json:"text"`
	Line  int    `json:"line"`
	Level int    `json:"level"`
}

type ImageResolver func(dest string) (string, bool)

var imageResolverKey = parser.NewContextKey()

type Renderer interface {
	Render(src string) string
	RenderPreview(src string, images ImageResolver) string
	Outline(src string) []Heading
	NoteLinks(src string) []NoteLink
}

type Adapter struct {
	md goldmark.Markdown
}

func New() *Adapter {
	return &Adapter{md: goldmark.New(
		goldmark.WithExtensions(
			extension.Table,
			extension.Strikethrough,
			extension.NewTypographer(extension.WithTypographicSubstitutions(extension.TypographicSubstitutions{
				extension.LeftDoubleQuote:  []byte("“"),
				extension.RightDoubleQuote: []byte("”"),
				extension.LeftSingleQuote:  []byte("‘"),
				extension.RightSingleQuote: []byte("’"),
				extension.Apostrophe:       []byte("’"),
				extension.EnDash:           nil,
				extension.EmDash:           nil,
				extension.Ellipsis:         nil,
				extension.LeftAngleQuote:   nil,
				extension.RightAngleQuote:  nil,
			})),
		),
		goldmark.WithParser(parser.NewParser(
			parser.WithBlockParsers(blockParsers()...),
			parser.WithInlineParsers(inlineParsers()...),
			parser.WithParagraphTransformers(parser.DefaultParagraphTransformers()...),
		)),
		goldmark.WithParserOptions(
			parser.WithASTTransformers(
				util.Prioritized(alertTransformer{}, 40),
				util.Prioritized(tagTransformer{}, 45),
				util.Prioritized(mergeTextTransformer{}, 50),
				util.Prioritized(headingTransformer{}, 100),
				util.Prioritized(linkTransformer{}, 200),
				util.Prioritized(previewMarks{}, 250),
				util.Prioritized(taskTransformer{}, 300),
				util.Prioritized(extension.NewFootnoteASTTransformer(), 999),
			),
		),
		goldmark.WithRendererOptions(
			renderer.WithNodeRenderers(util.Prioritized(nodeRenderer{}, 1), footnoteRenderer()),
		),
	)}
}

var newlines = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\x00", "\uFFFD")

func (a *Adapter) ParseTerminal(source []byte) ast.Node {
	context := parser.NewContext()
	context.Set(imageResolverKey, ImageResolver(func(dest string) (string, bool) { return dest, true }))
	return a.md.Parser().Parse(text.NewReader(source), parser.WithContext(context))
}

func (a *Adapter) Render(src string) string { return a.convert(src, nil, false) }

func (a *Adapter) RenderPreview(src string, images ImageResolver) string {
	return a.convert(src, images, true)
}

func (a *Adapter) convert(src string, images ImageResolver, preview bool) string {
	var out bytes.Buffer
	context := parser.NewContext()
	context.Set(imageResolverKey, images)
	if preview {
		context.Set(previewSourceKey, src)
	}
	if err := a.md.Convert([]byte(newlines.Replace(src)), &out, parser.WithContext(context)); err != nil {
		return ""
	}
	return out.String()
}

func (a *Adapter) Outline(src string) []Heading {
	source := []byte(newlines.Replace(src))
	doc := a.md.Parser().Parse(text.NewReader(source))
	headings := []Heading{}
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if h, ok := n.(*ast.Heading); ok && entering {
			headings = append(headings, headingInfo(h))
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	return headings
}
