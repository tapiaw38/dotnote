package htmlexport

import (
	"encoding/base64"
	"errors"
	"fmt"
	"html"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

type Page struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Filename string `json:"filename"`
	HTML     string `json:"html"`
}

type AttachmentReader interface {
	Read(id string) ([]byte, error)
}

type renderer struct {
	attachments AttachmentReader
}

const baseCSS = `
:root { color-scheme: light; --ink:#202124; --muted:#61646a; --line:#e1e2e5; --paper:#fff; --code:#f6f8fa; --link:#087f77; }
* { box-sizing: border-box; }
body { margin: 0; background: var(--paper); color: var(--ink); font: 15px/1.55 Arial, "Liberation Sans", sans-serif; }
main.markdown { max-width: 860px; margin: 0 auto; padding: 32px 24px 64px; overflow-wrap: anywhere; }
h1,h2,h3,h4 { line-height: 1.25; margin-bottom: .55em; }
h1,h2 { border-bottom: 1px solid var(--line); padding-bottom: .3em; }
a { color: var(--link); }
sub, sup { line-height: 0; }
code { font: .91em "SFMono-Regular", Consolas, "Liberation Mono", Menlo, monospace; background: var(--code); border-radius: 3px; padding: 1px 3px; }
pre { background: var(--code); border: 1px solid var(--line); border-radius: 5px; padding: 10px; overflow: auto; white-space: pre-wrap; word-break: break-word; }
pre code { background: transparent; padding: 0; border-radius: 0; }
blockquote { border-left: 3px solid #9bb1c6; margin-left: 0; padding-left: 12px; color: var(--muted); }
table { border-collapse: collapse; }
th, td { border: 1px solid var(--line); padding: 4px 8px; }
img { max-width: 100%; height: auto; }
.img { max-width: 100%; height: auto; }
.math.display { display: block; overflow-x: auto; margin: .8em 0; text-align: center; }
.math-error { color: #8c1f36; background: #ffe5e9; border-radius: 3px; padding: 0 3px; font-family: monospace; }
.color-swatch { display: inline-block; width: 1em; height: 1em; vertical-align: middle; margin-left: 4px; border-radius: 3px; border: 1px solid var(--line); }
.mermaid-diagram svg { max-width: 100%; height: auto; }
.mermaid-diagram { overflow-x: auto; }
.md-task-done { text-decoration: line-through; }
.md-code { margin: 1em 0; border: 1px solid var(--line); border-radius: 5px; background: var(--code); overflow: hidden; }
.md-code pre { margin: 0; border: 0; border-radius: 0; tab-size: 4; }
.md-code-head { display: flex; gap: 10px; align-items: baseline; padding: 5px 10px; border-bottom: 1px solid var(--line); font-size: 12px; color: var(--muted); }
.md-code-file { font-family: "SFMono-Regular", Consolas, "Liberation Mono", Menlo, monospace; color: var(--ink); }
.md-code-language { margin-left: auto; white-space: nowrap; }
.md-code-language:first-child { margin-left: 0; }
.md-code-row { display: block; min-height: 1.55em; }
.md-code-numbered { counter-reset: md-line var(--md-first-line, 0); }
.md-code-numbered .md-code-row { counter-increment: md-line; padding-left: calc(var(--md-line-digits, 1ch) + 1.4em); text-indent: calc(-1 * (var(--md-line-digits, 1ch) + 1.4em)); }
.md-code-numbered .md-code-row::before { content: counter(md-line); display: inline-block; width: var(--md-line-digits, 1ch); margin-right: 1.4em; text-align: right; text-indent: 0; color: var(--muted); }
.tok-keyword, .tok-operatorKeyword { color: #7c3aed; }
.tok-string, .tok-string2, .tok-inserted { color: #178449; }
.tok-number, .tok-bool, .tok-atom, .tok-literal, .tok-deleted { color: #b34423; }
.tok-typeName, .tok-className, .tok-namespace, .tok-macroName, .tok-link, .tok-url { color: #087f77; }
.tok-heading { color: #be185d; font-weight: bold; }
.tok-meta { color: #285cbb; }
.tok-comment { color: var(--muted); font-style: italic; }
.tok-emphasis { font-style: italic; }
.tok-strong { font-weight: bold; }
.md-alert { --alert: #0969da; margin: 1em 0; padding: 8px 14px; border-left: 3px solid var(--alert); background: #f0f6fd; break-inside: avoid; }
.md-alert > :last-child { margin-bottom: 0; }
.md-alert-title + * { margin-top: 0; }
.md-alert-title { margin: 0 0 4px; font-weight: bold; color: var(--alert); }
.md-alert-tip { --alert: #1a7f37; background: #eff7f1; }
.md-alert-important { --alert: #8250df; background: #f6f2fd; }
.md-alert-warning { --alert: #9a6700; background: #faf6ee; }
.md-alert-caution { --alert: #cf222e; background: #fcf0f1; }
.footnotes { margin-top: 2em; font-size: .9em; color: var(--muted); }
.footnotes hr { border: 0; border-top: 1px solid var(--line); }
`

var mediaImage = regexp.MustCompile(`src="/media/([a-f0-9]{64}\.[a-z0-9]{1,10})"`)
var noteLink = regexp.MustCompile(`(?is)<a\s+href="dotnote:([0-9a-f-]{36})(#[^"]*)?"[^>]*>(.*?)</a>`)

func safeFilename(name string, fallback string) string {
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || strings.ContainsRune(`<>:"|?*/\`, r) {
			return '-'
		}
		return r
	}, name)
	name = strings.TrimSpace(strings.Trim(name, "."))
	if name == "" || name == "." || name == ".." {
		name = fallback
	}
	if !filepath.IsLocal(name) {
		name = "_" + name
	}
	if !strings.HasSuffix(strings.ToLower(name), ".html") {
		name += ".html"
	}
	return name
}

func (s renderer) embedImages(rendered string) (string, error) {
	var firstErr error
	result := mediaImage.ReplaceAllStringFunc(rendered, func(match string) string {
		if s.attachments == nil {
			return match
		}
		groups := mediaImage.FindStringSubmatch(match)
		if len(groups) < 2 {
			return match
		}
		id := groups[1]
		data, err := s.attachments.Read(id)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			return match
		}
		mime := mimeType(id)
		return fmt.Sprintf(`src="data:%s;base64,%s"`, mime, base64.StdEncoding.EncodeToString(data))
	})
	if firstErr != nil && !errors.Is(firstErr, os.ErrNotExist) {
		return "", firstErr
	}
	return result, nil
}

func mimeType(id string) string {
	ext := strings.ToLower(filepath.Ext(id))
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".svg":
		return "image/svg+xml"
	default:
		return "image/png"
	}
}

func (s renderer) rewriteLinks(rendered string, current Page, pages []Page) string {
	filenames := map[string]string{}
	for _, page := range pages {
		if page.ID != "" {
			filenames[page.ID] = safeFilename(page.Filename, safeFilename(page.Title, page.ID))
		}
	}
	return noteLink.ReplaceAllStringFunc(rendered, func(match string) string {
		groups := noteLink.FindStringSubmatch(match)
		if len(groups) < 4 {
			return match
		}
		id, fragment, inner := strings.ToLower(groups[1]), groups[2], groups[3]
		target, included := filenames[id]
		if !included {
			return inner
		}
		if id == strings.ToLower(current.ID) {
			if fragment == "" {
				return inner
			}
			return `<a href="` + html.EscapeString(fragment) + `">` + inner + `</a>`
		}
		return `<a href="` + html.EscapeString(target+fragment) + `">` + inner + `</a>`
	})
}

func (s renderer) renderPage(page Page, pages []Page) (string, error) {
	body, err := s.embedImages(page.HTML)
	if err != nil {
		return "", err
	}
	body = s.rewriteLinks(body, page, pages)
	title := strings.TrimSpace(page.Title)
	if title == "" {
		title = "Untitled note"
	}
	return "<!doctype html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n<title>" + html.EscapeString(title) + "</title>\n<style>" + baseCSS + "</style>\n</head>\n<body>\n<main class=\"markdown\">\n" + body + "\n</main>\n</body>\n</html>\n", nil
}

func assignFilenames(pages []Page) {
	used := map[string]bool{}
	for i := range pages {
		base := safeFilename(pages[i].Filename, safeFilename(pages[i].Title, pages[i].ID))
		name := base
		for suffix := 2; used[strings.ToLower(name)]; suffix++ {
			name = strings.TrimSuffix(base, ".html") + fmt.Sprintf("-%d.html", suffix)
		}
		used[strings.ToLower(name)] = true
		pages[i].Filename = name
	}
}
