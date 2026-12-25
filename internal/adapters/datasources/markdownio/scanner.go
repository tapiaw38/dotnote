package markdownio

import (
	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/fsutil"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

type Scanner struct{}

func NewScanner() *Scanner { return &Scanner{} }
func (*Scanner) ScanFile(path string) (ImportScan, error) {
	name := ImportedTitle(path)
	if !strings.EqualFold(filepath.Ext(path), ".md") && !strings.EqualFold(filepath.Ext(path), ".markdown") {
		return ImportScan{}, apperrors.NewApplicationError(mappings.ImportFileTypeError, nil)
	}
	text, _, modified, err := readBounded(path, domain.MaxNoteBytes)
	if err != nil {
		return ImportScan{}, err
	}
	title := name
	if title == "" {
		title = "Untitled note"
	}
	return ImportScan{Name: name, Files: []ImportFile{{Title: title, Body: text, UpdatedAt: modified}}}, nil
}
func (*Scanner) ScanFolder(root string) (ImportScan, error) {
	base, err := filepath.EvalSymlinks(root)
	if err != nil {
		return ImportScan{}, err
	}
	info, err := os.Lstat(base)
	if err != nil {
		return ImportScan{}, err
	}
	if !info.IsDir() {
		return ImportScan{}, apperrors.NewApplicationError(mappings.ImportFolderInvalidError, nil)
	}
	type pending struct {
		path     string
		sections []string
	}
	stack := []pending{{path: base}}
	files := []ImportFile{}
	total, seen := 0, 0
	for len(stack) > 0 {
		entry := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		entries, err := os.ReadDir(entry.path)
		if err != nil {
			return ImportScan{}, err
		}
		for _, item := range entries {
			seen++
			if seen > 20000 {
				return ImportScan{}, apperrors.NewApplicationError(mappings.ImportEntriesLimitError, nil)
			}
			if strings.HasPrefix(item.Name(), ".") || item.Type()&os.ModeSymlink != 0 {
				continue
			}
			child := filepath.Join(entry.path, item.Name())
			if item.IsDir() {
				if len(entry.sections) >= 32 {
					return ImportScan{}, apperrors.NewApplicationError(mappings.ImportDepthLimitError, nil)
				}
				sections := append(append([]string{}, entry.sections...), item.Name())
				stack = append(stack, pending{child, sections})
				continue
			}
			if !item.Type().IsRegular() || (!strings.EqualFold(filepath.Ext(item.Name()), ".md") && !strings.EqualFold(filepath.Ext(item.Name()), ".markdown")) {
				continue
			}
			if len(files) >= MaxImportNotes {
				return ImportScan{}, apperrors.NewApplicationError(mappings.ImportCountLimitError, nil)
			}
			limit := domain.MaxNoteBytes
			if MaxImportBytes-total < limit {
				limit = MaxImportBytes - total
			}
			text, size, modified, err := readBounded(child, limit)
			if err != nil {
				return ImportScan{}, apperrors.Wrap(mappings.ImportReadError, err).WithMessage(fmt.Sprintf("Could not import “%s”: %s", item.Name(), apperrors.Wrap(mappings.ImportReadError, err).Message()))
			}
			total += size
			title := ImportedTitle(item.Name())
			if title == "" {
				title = "Untitled note"
			}
			relative, _ := filepath.Rel(base, child)
			files = append(files, ImportFile{Sections: entry.sections, RelativePath: relative, Title: title, Body: text, UpdatedAt: modified})
		}
	}
	sort.Slice(files, func(i, j int) bool {
		a, b := strings.Join(files[i].Sections, "/"), strings.Join(files[j].Sections, "/")
		if a != b {
			return a < b
		}
		return files[i].Title < files[j].Title
	})
	name := filepath.Base(filepath.Clean(root))
	if name == "." || name == string(filepath.Separator) {
		name = "Imported notes"
	}
	return ImportScan{Name: name, Files: files}, nil
}
func readBounded(path string, limit int) (string, int, float64, error) {
	file, err := fsutil.OpenNoFollow(path, os.O_RDONLY, 0)
	if err != nil {
		return "", 0, 0, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", 0, 0, err
	}
	if !info.Mode().IsRegular() {
		return "", 0, 0, apperrors.NewApplicationError(mappings.ImportIrregularFileError, nil)
	}
	if info.Size() > int64(limit) {
		return "", 0, 0, apperrors.NewApplicationError(mappings.ImportSizeLimitError, nil)
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	if err != nil {
		return "", 0, 0, err
	}
	if int64(len(data)) != info.Size() {
		return "", 0, 0, apperrors.NewApplicationError(mappings.ImportChangedFileError, nil)
	}
	if !utf8.Valid(data) {
		return "", 0, 0, apperrors.NewApplicationError(mappings.ImportEncodingError, nil)
	}
	text := strings.TrimPrefix(string(data), "\ufeff")
	return text, len(data), float64(info.ModTime().UnixMilli()), nil
}
