package markdown

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/net/idna"
)

var (
	assetID    = regexp.MustCompile(`^[a-f0-9]{64}\.[a-z0-9]{1,10}$`)
	noteLink   = regexp.MustCompile(`(?i)^dotnote:(?://)?([0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})/?(?:#([\p{L}\p{N}_-]+))?$`)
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
	dest = canonicalNoteLink(punycodeHost(dest))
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
