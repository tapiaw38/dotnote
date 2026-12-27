package markdown

import (
	"bytes"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/net/idna"
	"golang.org/x/text/unicode/norm"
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

func (a *Adapter) Render(src string) string { return a.RenderPreview(src, nil) }

func (a *Adapter) RenderPreview(src string, images ImageResolver) string {
	var out bytes.Buffer
	context := parser.NewContext()
	context.Set(imageResolverKey, images)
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

const (
	attrID      = "dn-id"
	attrSlug    = "dn-slug"
	attrText    = "dn-text"
	attrLine    = "dn-line"
	attrInvalid = "dn-invalid"
)

func headingInfo(h *ast.Heading) Heading {
	id, _ := h.AttributeString(attrID)
	txt, _ := h.AttributeString(attrText)
	line, _ := h.AttributeString(attrLine)
	return Heading{ID: id.(string), Text: txt.(string), Line: line.(int), Level: h.Level}
}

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

type mathInline struct {
	ast.BaseInline
	value string
}

var kindMathInline = ast.NewNodeKind("DotnoteMathInline")

func (n *mathInline) Kind() ast.NodeKind   { return kindMathInline }
func (n *mathInline) Dump(s []byte, l int) { ast.DumpHelper(n, s, l, nil, nil) }

type mathBlock struct {
	ast.BaseBlock
	value  string
	parts  []string
	closed bool
}

var kindMathBlock = ast.NewNodeKind("DotnoteMathBlock")

func (n *mathBlock) Kind() ast.NodeKind   { return kindMathBlock }
func (n *mathBlock) Dump(s []byte, l int) { ast.DumpHelper(n, s, l, nil, nil) }

type mathBlockParser struct{}

func (mathBlockParser) Trigger() []byte { return []byte{'$'} }

func (mathBlockParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	line, _ := reader.PeekLine()
	offset := pc.BlockOffset()
	if offset < 0 || !bytes.HasPrefix(line[offset:], []byte("$$")) {
		return nil, parser.NoChildren
	}
	node := &mathBlock{}
	node.consume(reader, offset+2)
	return node, parser.NoChildren
}

func (mathBlockParser) Continue(node ast.Node, reader text.Reader, pc parser.Context) parser.State {
	block := node.(*mathBlock)
	if block.closed {
		return parser.Close
	}
	block.consume(reader, 0)
	return parser.Continue | parser.NoChildren
}

func (mathBlockParser) Close(node ast.Node, reader text.Reader, pc parser.Context) {
	block := node.(*mathBlock)
	block.value = strings.TrimSpace(strings.Join(block.parts, "\n"))
}

func (n *mathBlock) consume(reader text.Reader, skip int) {
	line, segment := reader.PeekLine()
	content := line[skip:]
	if end := bytes.Index(content, []byte("$$")); end >= 0 {
		n.closed = true
		if end > 0 {
			n.parts = append(n.parts, strings.TrimSpace(string(content[:end])))
		}
		tail := text.NewSegment(segment.Start-segment.Padding+skip+end+2, segment.Stop)
		tail = tail.TrimLeftSpace(reader.Source())
		tail = tail.TrimRightSpace(reader.Source())
		if tail.Len() > 0 {
			n.Lines().Append(tail)
		}
	} else {
		n.parts = append(n.parts, strings.TrimSpace(string(content)))
	}
	reader.AdvanceToEOL()
}
func (mathBlockParser) CanInterruptParagraph() bool { return true }
func (mathBlockParser) CanAcceptIndentedLine() bool { return false }

type mathParser struct{}

func (mathParser) Trigger() []byte { return []byte{'$'} }

func (mathParser) Parse(parent ast.Node, reader text.Reader, _ parser.Context) ast.Node {
	line, _ := reader.PeekLine()
	if len(line) < 3 || line[0] != '$' || line[1] == '$' {
		return nil
	}
	for i := 1; i < len(line); i++ {
		if line[i] == '\\' {
			i++
			continue
		}
		if line[i] == '$' {
			if i == 1 {
				return nil
			}
			value := string(line[1:i])
			reader.Advance(i + 1)
			return &mathInline{value: value}
		}
	}
	return nil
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

var slugRun = regexp.MustCompile(`[^\p{L}\p{N}_-]+`)

func slugify(text string) string {
	s := strings.ToLower(norm.NFKC.String(text))
	s = slugRun.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "heading"
	}
	return s
}

func plainText(n ast.Node, source []byte) string {
	var b strings.Builder
	var walk func(ast.Node)
	walk = func(n ast.Node) {
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			switch v := c.(type) {
			case *ast.Text:
				b.WriteString(replacements(unescape(v.Segment.Value(source))))
			case *ast.String:
				b.Write(v.Value)
			case *ast.CodeSpan:
				for cc := v.FirstChild(); cc != nil; cc = cc.NextSibling() {
					if t, ok := cc.(*ast.Text); ok {
						b.Write(t.Segment.Value(source))
					}
				}
			case *ast.RawHTML:
				for i := 0; i < v.Segments.Len(); i++ {
					seg := v.Segments.At(i)
					b.Write(seg.Value(source))
				}
			default:
				walk(c)
			}
		}
	}
	walk(n)
	return b.String()
}

func unescape(b []byte) []byte {
	return util.ResolveEntityNames(util.UnescapePunctuations(b))
}

type mergeTextTransformer struct{}

func (mergeTextTransformer) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		for c := n.FirstChild(); c != nil; {
			cur, ok := c.(*ast.Text)
			next, nextOK := c.NextSibling().(*ast.Text)
			if !ok || !nextOK || cur.IsRaw() != next.IsRaw() || cur.SoftLineBreak() || cur.HardLineBreak() || cur.Segment.Stop != next.Segment.Start {
				c = c.NextSibling()
				continue
			}
			cur.Segment.Stop = next.Segment.Stop
			cur.SetSoftLineBreak(next.SoftLineBreak())
			cur.SetHardLineBreak(next.HardLineBreak())
			n.RemoveChild(n, next)
		}
		return ast.WalkContinue, nil
	})
}

type headingTransformer struct{}

func (headingTransformer) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	source := reader.Source()
	counts := map[string]int{}
	used := map[string]bool{}
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		h, ok := n.(*ast.Heading)
		if !ok || !entering {
			return ast.WalkContinue, nil
		}
		txt := strings.TrimSpace(plainText(h, source))
		slug := slugify(txt)
		suffix := counts[slug]
		var id string
		for {
			suffix++
			id = slug
			if suffix != 1 {
				id = slug + "-" + itoa(suffix)
			}
			if !used[id] {
				break
			}
		}
		counts[slug] = suffix
		used[id] = true
		if txt == "" {
			txt = "Untitled heading"
		}
		h.SetAttributeString(attrID, id)
		h.SetAttributeString(attrText, txt)
		if _, ok := h.AttributeString(attrLine); !ok && h.Lines().Len() > 0 {
			h.SetAttributeString(attrLine, 1+bytes.Count(source[:h.Lines().At(0).Start], []byte("\n")))
		}
		return ast.WalkSkipChildren, nil
	})
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var d []byte
	for ; n > 0; n /= 10 {
		d = append([]byte{byte('0' + n%10)}, d...)
	}
	return string(d)
}

var (
	assetID    = regexp.MustCompile(`^[a-f0-9]{64}\.[a-z0-9]{1,10}$`)
	noteLink   = regexp.MustCompile(`(?i)^dotnote:([0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})(?:#([\p{L}\p{N}_-]+))?$`)
	badProto   = regexp.MustCompile(`(?i)^(vbscript|javascript|file|data):`)
	goodData   = regexp.MustCompile(`(?i)^data:image/(gif|png|jpeg|webp);`)
	rasterExts = map[string]bool{"png": true, "jpg": true, "gif": true, "webp": true}
)

func parseAttachment(uri string) string {
	id, ok := strings.CutPrefix(uri, "dotnote-asset:")
	if ok && assetID.MatchString(id) {
		return id
	}
	return ""
}

func isRemote(address string) bool {
	return len(address) > 8 && strings.EqualFold(address[:8], "https://")
}

func isRaster(id string) bool {
	_, ext, _ := strings.Cut(id, ".")
	return assetID.MatchString(id) && rasterExts[ext]
}

func validLink(href string) bool {
	if len(href) >= 8 && strings.EqualFold(href[:8], "dotnote:") {
		decoded, err := url.PathUnescape(href)
		return err == nil && noteLink.MatchString(decoded)
	}
	if len(href) >= 14 && strings.EqualFold(href[:14], "dotnote-asset:") {
		return parseAttachment(href) != ""
	}
	return !badProto.MatchString(href) || goodData.MatchString(href)
}

const hexUpper = "0123456789ABCDEF"

func punycodeHost(dest string) string {
	lower := strings.ToLower(dest)
	var start int
	switch {
	case strings.HasPrefix(lower, "http://"), strings.HasPrefix(lower, "https://"):
		start = strings.Index(dest, "//") + 2
	case strings.HasPrefix(lower, "mailto:"):
		start = len("mailto:")
	default:
		return dest
	}
	end := len(dest)
	if i := strings.IndexAny(dest[start:], "/?#"); i >= 0 {
		end = start + i
	}
	authority := dest[start:end]
	prefix, host := "", authority
	if i := strings.LastIndex(host, "@"); i >= 0 {
		prefix, host = host[:i+1], host[i+1:]
	}
	suffix := ""
	if i := strings.LastIndex(host, ":"); i >= 0 && !strings.Contains(host[i:], "]") {
		host, suffix = host[:i], host[i:]
	}
	if ascii, err := idna.Lookup.ToASCII(host); err == nil {
		host = ascii
	}
	return dest[:start] + prefix + host + suffix + dest[end:]
}

func normalizeLink(dest string) string {
	dest = punycodeHost(dest)
	var b strings.Builder
	for i := 0; i < len(dest); i++ {
		c := dest[i]
		switch {
		case c == '%' && i+2 < len(dest)+0 && isHex(dest[i+1]) && isHex(dest[i+2]):
			b.WriteByte(c)
		case c < 0x80 && (c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte(";/?:@&=+$,-_.!~*'()#", c) >= 0):
			b.WriteByte(c)
		default:
			b.WriteByte('%')
			b.WriteByte(hexUpper[c>>4])
			b.WriteByte(hexUpper[c&15])
		}
	}
	return b.String()
}

func isHex(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

type linkTransformer struct{}

func (linkTransformer) Transform(doc *ast.Document, reader text.Reader, context parser.Context) {
	images, _ := context.Get(imageResolverKey).(ImageResolver)
	var targets []ast.Node
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch v := n.(type) {
		case *ast.Link:
			if !validLink(normalizeLink(string(v.Destination))) {
				targets = append(targets, n)
			}
		case *ast.Image:
			targets = append(targets, n)
		}
		return ast.WalkContinue, nil
	})
	for _, n := range targets {
		parent := n.Parent()
		if parent == nil {
			continue
		}
		switch v := n.(type) {
		case *ast.Link:
			parent.InsertBefore(parent, n, ast.NewString([]byte("[")))
			for c := n.FirstChild(); c != nil; c = n.FirstChild() {
				n.RemoveChild(n, c)
				parent.InsertBefore(parent, n, c)
			}
			parent.InsertBefore(parent, n, ast.NewString([]byte("]("+string(v.Destination)+")")))
		case *ast.Image:
			if !validLink(normalizeLink(string(v.Destination))) {
				parent.InsertBefore(parent, n, ast.NewString([]byte("![")))
				for c := n.FirstChild(); c != nil; c = n.FirstChild() {
					n.RemoveChild(n, c)
					parent.InsertBefore(parent, n, c)
				}
				parent.InsertBefore(parent, n, ast.NewString([]byte("]("+string(v.Destination)+")")))
				break
			}
			id := parseAttachment(string(v.Destination))
			if id != "" && isRaster(id) {
				v.SetAttributeString("dn-media", "/media/"+id)
				continue
			}
			if id == "" && images != nil {
				if address := string(util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(v.Destination)))); isRemote(address) {
					v.SetAttributeString("dn-remote", true)
					v.SetAttributeString("dn-media", address)
					continue
				}
				if address, ok := images(string(v.Destination)); ok {
					v.SetAttributeString("dn-media", address)
					continue
				}
			}
			label := ast.NewString([]byte(plainTextRaw(n, reader.Source())))
			label.SetRaw(true)
			parent.InsertBefore(parent, n, label)
		}
		if _, ok := n.(*ast.Image); ok {
			if _, kept := n.AttributeString("dn-media"); kept {
				continue
			}
		}
		parent.RemoveChild(parent, n)
	}
}

func plainTextRaw(n ast.Node, source []byte) string {
	var b strings.Builder
	var walk func(ast.Node)
	walk = func(n ast.Node) {
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			switch v := c.(type) {
			case *ast.Text:
				b.Write(v.Segment.Value(source))
			case *ast.String:
				b.Write(v.Value)
			case *ast.CodeSpan:
				b.WriteByte('`')
				walk(v)
				b.WriteByte('`')
			default:
				walk(c)
			}
		}
	}
	walk(n)
	return b.String()
}

type taskDone struct{ ast.BaseInline }

var kindTaskDone = ast.NewNodeKind("DotnoteTaskDone")

func (*taskDone) Kind() ast.NodeKind     { return kindTaskDone }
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

type nodeRenderer struct{}

func (nodeRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindHeading, renderHeading)
	reg.Register(ast.KindBlockquote, renderBlockquote)
	reg.Register(ast.KindFencedCodeBlock, renderFencedCode)
	reg.Register(ast.KindText, renderText)
	reg.Register(ast.KindString, renderString)
	reg.Register(ast.KindRawHTML, renderRawHTML)
	reg.Register(ast.KindLink, renderLink)
	reg.Register(ast.KindImage, renderImage)
	reg.Register(extast.KindStrikethrough, renderStrikethrough)
	reg.Register(extast.KindTaskCheckBox, renderCheckbox)
	reg.Register(kindTaskDone, renderTaskDone)
	reg.Register(kindMathInline, renderMathInline)
	reg.Register(kindMathBlock, renderMathBlock)
	reg.Register(kindCommentBlock, renderCommentBlock)
	reg.Register(kindCommentInline, renderCommentInline)
	reg.Register(kindTagSpan, renderTagSpan)
}

func renderMathInline(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	value := n.(*mathInline).value
	_, _ = w.WriteString(`<span class="math" data-tex="` + attr([]byte(value)) + `">$` + attr([]byte(value)) + `$</span>`)
	return ast.WalkSkipChildren, nil
}

func renderMathBlock(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		value := n.(*mathBlock).value
		_, _ = w.WriteString(`<div class="math display" data-tex="` + attr([]byte(value)) + `">$$` + attr([]byte(value)) + `$$</div>` + "\n")
	}
	return renderTrailingText(w, n, entering), nil
}

func escape(w util.BufWriter, b []byte) {
	_, _ = w.Write(util.EscapeHTML(b))
}

func renderHeading(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	h := n.(*ast.Heading)
	if entering {
		info := headingInfo(h)
		_, _ = w.WriteString("<h" + itoa(h.Level) + ` id="dn-heading-` + info.ID + `" data-heading="` + info.ID + `">`)
	} else {
		_, _ = w.WriteString("</h" + itoa(h.Level) + ">\n")
	}
	return ast.WalkContinue, nil
}

func renderText(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	t := n.(*ast.Text)
	segment := t.Segment
	value := segment.Value(source)
	if t.IsRaw() {
		escape(w, value)
	} else {
		html.NewWriter().Write(w, []byte(curlyLeftovers(replacements(value))))
	}
	switch {
	case t.HardLineBreak():
		_, _ = w.WriteString("<br>\n")
	case t.SoftLineBreak():
		_ = w.WriteByte('\n')
	}
	return ast.WalkContinue, nil
}

func renderString(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	str := n.(*ast.String)
	switch {
	case str.IsCode():
		_, _ = w.Write(str.Value)
	case str.IsRaw():
		escape(w, str.Value)
	default:
		html.NewWriter().Write(w, []byte(replacements(str.Value)))
	}
	return ast.WalkContinue, nil
}

func renderRawHTML(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		raw := n.(*ast.RawHTML)
		for i := 0; i < raw.Segments.Len(); i++ {
			seg := raw.Segments.At(i)
			escape(w, seg.Value(source))
		}
	}
	return ast.WalkSkipChildren, nil
}

func attr(b []byte) string {
	return string(util.EscapeHTML(b))
}

func renderLink(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		l := n.(*ast.Link)
		_, _ = w.WriteString(`<a href="` + attr([]byte(normalizeLink(string(l.Destination)))) + `"`)
		if len(l.Title) > 0 {
			_, _ = w.WriteString(` title="` + attr(l.Title) + `"`)
		}
		_ = w.WriteByte('>')
	} else {
		_, _ = w.WriteString("</a>")
	}
	return ast.WalkContinue, nil
}

var imageSizeToken = regexp.MustCompile(`(?i)^([wh]):(\d{1,4}%?)$`)

func parseImageAlt(raw string) (alt string, width, height string) {
	kept := make([]string, 0)
	for _, token := range strings.Fields(raw) {
		m := imageSizeToken.FindStringSubmatch(token)
		if m == nil {
			kept = append(kept, token)
			continue
		}
		value := m[2]
		if strings.EqualFold(m[1], "w") && width == "" {
			width = value
		} else if strings.EqualFold(m[1], "h") && height == "" {
			height = value
		}
	}
	return strings.Join(kept, " "), width, height
}

func renderImage(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	address, _ := n.AttributeString("dn-media")
	rawAlt := plainTextRaw(n, source)
	alt, width, height := parseImageAlt(rawAlt)
	if _, remote := n.AttributeString("dn-remote"); remote {
		_, _ = w.WriteString(`<span class="md-remote-image" data-src="` + attr([]byte(address.(string))) + `" data-width="` + attr([]byte(width)) + `" data-height="` + attr([]byte(height)) + `">` + attr([]byte(alt)) + `</span>`)
		return ast.WalkSkipChildren, nil
	}
	_, _ = w.WriteString(`<img src="` + attr([]byte(address.(string))) + `" alt="` + attr([]byte(alt)) + `" loading="lazy"`)
	if width != "" {
		if strings.HasSuffix(width, "%") {
			_, _ = w.WriteString(` style="width:` + attr([]byte(width)) + `"`)
		} else {
			_, _ = w.WriteString(` width="` + attr([]byte(width)) + `"`)
		}
	}
	if height != "" {
		if strings.HasSuffix(height, "%") {
			if width == "" {
				_, _ = w.WriteString(` style="height:` + attr([]byte(height)) + `"`)
			}
		} else {
			_, _ = w.WriteString(` height="` + attr([]byte(height)) + `"`)
		}
	}
	if title := n.(*ast.Image).Title; len(title) > 0 {
		_, _ = w.WriteString(` title="` + attr(title) + `"`)
	}
	_ = w.WriteByte('>')
	return ast.WalkSkipChildren, nil
}

func renderStrikethrough(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		_, _ = w.WriteString("<s>")
	} else {
		_, _ = w.WriteString("</s>")
	}
	return ast.WalkContinue, nil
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
