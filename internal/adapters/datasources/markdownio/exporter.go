package markdownio

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"dotnote/internal/adapters/markdown"
	"dotnote/internal/domain"
	"dotnote/internal/platform/fsutil"
)

type AttachmentReader interface {
	Read(string) ([]byte, error)
}

type Exporter struct{ attachments AttachmentReader }

func NewExporter(store AttachmentReader) *Exporter { return &Exporter{attachments: store} }

type exportAssets struct {
	parent  string
	store   AttachmentReader
	written map[string]string
	missing map[string]bool
}

func (a *exportAssets) rewrite(body, noteDir string) (string, error) {
	return markdown.RewriteAttachmentURLs(body, func(id string) (string, error) {
		if a.store == nil {
			return "dotnote-asset:" + id, nil
		}
		file, ok := a.written[id]
		if !ok && !a.missing[id] {
			data, err := a.store.Read(id)
			if err != nil {
				if errors.Is(err, os.ErrNotExist) {
					a.missing[id] = true
					return "dotnote-asset:" + id, nil
				}
				return "", err
			}
			if a.parent == "" {
				folder, err := os.MkdirTemp(filepath.Dir(noteDir), "Dotnote Attachments ")
				if err != nil {
					return "", err
				}
				a.parent = folder
			}
			file = filepath.Join(a.parent, id)
			if err := fsutil.WriteFile(file, data); err != nil {
				return "", err
			}
			a.written[id] = file
		}
		if a.missing[id] {
			return "dotnote-asset:" + id, nil
		}
		relative, err := filepath.Rel(noteDir, file)
		if err != nil {
			return "", err
		}
		segments := strings.Split(filepath.ToSlash(relative), "/")
		for i := range segments {
			segments[i] = url.PathEscape(segments[i])
		}
		return strings.Join(segments, "/"), nil
	})
}
func (e *Exporter) ExportSingle(file string, note domain.Note) (ExportResult, error) {
	parent := filepath.Dir(file)
	assets := &exportAssets{store: e.attachments, written: map[string]string{}, missing: map[string]bool{}}
	title := strings.TrimSpace(note.Title)
	if title == "" {
		title = "Untitled"
	}
	body, err := assets.rewrite("# "+title+"\n\n"+note.Body, parent)
	if err != nil {
		return ExportResult{}, err
	}
	if err := fsutil.WriteFile(file, []byte(body)); err != nil {
		return ExportResult{}, err
	}
	return ExportResult{File: file, Count: 1, Attachments: len(assets.written), MissingAttachments: len(assets.missing)}, nil
}
func (e *Exporter) ExportTree(parent string, data *domain.Library, notebookID *string) (ExportResult, error) {
	if data == nil {
		return ExportResult{}, errors.New("empty library")
	}
	selected := ""
	rootName := ""
	if notebookID != nil {
		found := false
		for _, book := range data.Notebooks {
			if book.ID == *notebookID {
				found = true
				rootName = safeName(book.Name, "Notebook")
			}
		}
		if !found {
			return ExportResult{}, errors.New("Notebook no longer exists.")
		}
		selected = *notebookID
	}
	root, err := os.MkdirTemp(parent, "Dotnote Markdown ")
	if err != nil {
		return ExportResult{}, err
	}
	rootFolder := root
	if selected != "" {
		rootFolder = filepath.Join(root, rootName)
		if err := os.Mkdir(rootFolder, 0o700); err != nil {
			os.RemoveAll(root)
			return ExportResult{}, err
		}
	}
	children := map[string][]domain.Notebook{}
	notes := map[string][]domain.Note{}
	for _, book := range data.Notebooks {
		key := ""
		if book.ParentID != nil {
			key = *book.ParentID
		}
		children[key] = append(children[key], book)
	}
	for _, note := range data.Notes {
		if note.DeletedAt == nil {
			key := ""
			if note.NotebookID != nil {
				key = *note.NotebookID
			}
			notes[key] = append(notes[key], note)
		}
	}
	assets := &exportAssets{parent: root, store: e.attachments, written: map[string]string{}, missing: map[string]bool{}}
	type pending struct {
		id     string
		folder string
	}
	queue := []pending{{selected, rootFolder}}
	count := 0
	for len(queue) > 0 {
		node := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		used := map[string]bool{}
		reserve := func(base, ext string) string {
			name := base + ext
			for suffix := 2; used[strings.ToLower(name)]; suffix++ {
				name = base + " (" + strconv.Itoa(suffix) + ")" + ext
			}
			used[strings.ToLower(name)] = true
			return name
		}
		for _, book := range children[node.id] {
			folder := filepath.Join(node.folder, reserve(safeName(book.Name, "Notebook"), ""))
			if err := os.Mkdir(folder, 0o700); err != nil {
				os.RemoveAll(root)
				return ExportResult{}, err
			}
			queue = append(queue, pending{book.ID, folder})
		}
		for _, note := range notes[node.id] {
			filename := reserve(safeName(note.Title, "Untitled note"), ".md")
			file := filepath.Join(node.folder, filename)
			body, err := assets.rewrite(note.Body, node.folder)
			if err != nil {
				os.RemoveAll(root)
				return ExportResult{}, err
			}
			if err := fsutil.WriteFile(file, []byte(body)); err != nil {
				os.RemoveAll(root)
				return ExportResult{}, err
			}
			count++
		}
	}
	return ExportResult{Folder: root, Count: count, Attachments: len(assets.written), MissingAttachments: len(assets.missing)}, nil
}

var invalidName = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f\x7f]`)

func safeName(value, fallback string) string {
	value = invalidName.ReplaceAllString(value, "-")
	value = strings.Trim(value, " .")
	runes := []rune(value)
	if len(runes) > 44 {
		value = string(runes[:44])
	}
	value = strings.TrimRight(value, " .")
	if value == "" {
		value = fallback
	}
	upper := strings.ToUpper(strings.SplitN(value, ".", 2)[0])
	if upper == "CON" || upper == "PRN" || upper == "AUX" || upper == "NUL" || len(upper) == 4 && (strings.HasPrefix(upper, "COM") || strings.HasPrefix(upper, "LPT")) && unicode.IsDigit(rune(upper[3])) {
		value = "_" + value
	}
	return value
}
