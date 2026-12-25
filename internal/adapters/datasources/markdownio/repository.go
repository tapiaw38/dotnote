package markdownio

import (
	"path/filepath"
	"strings"

	"dotnote/internal/domain"
)

//go:generate mockgen -source=repository.go -destination=mocks/repository_mock.go -package=mocks

const (
	MaxImportNotes = 2500
	MaxImportBytes = 50 << 20
)

type (
	ExportResult struct {
		Folder             string
		File               string
		Count              int
		Attachments        int
		MissingAttachments int
	}

	ImportFile struct {
		Sections     []string
		RelativePath string
		Title        string
		Body         string
		UpdatedAt    float64
	}

	ImportScan struct {
		Name  string
		Files []ImportFile
	}

	ScanRepository interface {
		ScanFile(path string) (ImportScan, error)
		ScanFolder(path string) (ImportScan, error)
	}

	ExportRepository interface {
		ExportTree(parent string, data *domain.Library, notebookID *string) (ExportResult, error)
		ExportSingle(file string, note domain.Note) (ExportResult, error)
	}
)

func ImportedTitle(path string) string {
	base := filepath.Base(path)
	return strings.TrimSpace(strings.TrimSuffix(base, filepath.Ext(base)))
}
