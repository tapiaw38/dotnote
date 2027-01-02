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
		real := id
		if resolver, ok := s.attachments.(interface {
			Resolve(string) (string, bool, error)
		}); ok {
			resolved, _, resolveErr := resolver.Resolve(id)
			if resolveErr != nil {
				if firstErr == nil {
					firstErr = resolveErr
				}
				return match
			}
			real = resolved
		}
		data, err := s.attachments.Read(real)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			return match
		}
		mime := mimeType(real)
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
