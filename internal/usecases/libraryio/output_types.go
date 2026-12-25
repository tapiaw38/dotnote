package libraryio

import "dotnote/internal/adapters/datasources/markdownio"

type ExportResultOutputData struct {
	Folder             string `json:"folder,omitempty"`
	File               string `json:"file,omitempty"`
	Count              int    `json:"count"`
	Attachments        int    `json:"attachments"`
	MissingAttachments int    `json:"missingAttachments"`
}

func toExportResultOutputData(result markdownio.ExportResult) ExportResultOutputData {
	return ExportResultOutputData(result)
}
