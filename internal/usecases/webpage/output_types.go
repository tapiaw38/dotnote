package webpage

import "dotnote/internal/domain"

type PageTitleOutputData struct {
	Title string `json:"title"`
}

type SnippetOutputData struct {
	Code      string `json:"code"`
	Fence     string `json:"fence"`
	Filename  string `json:"filename"`
	FirstLine int    `json:"firstLine"`
}

func toSnippetOutputData(snippet domain.CodeSnippet) SnippetOutputData {
	return SnippetOutputData{
		Code:      snippet.Code,
		Fence:     snippet.Fence,
		Filename:  snippet.Filename,
		FirstLine: snippet.FirstLine,
	}
}
