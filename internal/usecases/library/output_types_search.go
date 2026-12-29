package library

import (
	"dotnote/internal/adapters/markdown"
	"dotnote/internal/domain"
	"dotnote/internal/platform/search"
)

type (
	SearchTermOutputData struct {
		Field string `json:"field"`
		Value string `json:"value"`
	}

	BacklinkLineOutputData struct {
		Line int    `json:"line"`
		Text string `json:"text"`
	}

	BacklinkOutputData struct {
		NoteID     string                   `json:"noteId"`
		Title      string                   `json:"title"`
		NotebookID *string                  `json:"notebookId"`
		Lines      []BacklinkLineOutputData `json:"lines"`
	}
)

func toBacklinkOutputData(note domain.Note, lines []BacklinkLineOutputData) BacklinkOutputData {
	return BacklinkOutputData{NoteID: note.ID, Title: note.Title, NotebookID: note.NotebookID, Lines: lines}
}

func toBacklinkLineOutputData(link markdown.NoteLink) BacklinkLineOutputData {
	return BacklinkLineOutputData{Line: link.Line, Text: link.Text}
}

func toSearchTermOutputDataList(query string) []SearchTermOutputData {
	terms := search.CompileQuery(query)
	data := make([]SearchTermOutputData, 0, len(terms))
	for _, term := range terms {
		if !term.Negative && (term.Field == "" || term.Field == "title") {
			data = append(data, SearchTermOutputData{Field: term.Field, Value: term.Value})
		}
	}
	return data
}
