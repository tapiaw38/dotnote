package markdown

import "dotnote/internal/adapters/markdown"

type HeadingOutputData struct {
	ID    string `json:"id"`
	Text  string `json:"text"`
	Line  int    `json:"line"`
	Level int    `json:"level"`
}

func toHeadingOutputDataList(headings []markdown.Heading) []HeadingOutputData {
	data := make([]HeadingOutputData, 0, len(headings))
	for _, heading := range headings {
		data = append(data, HeadingOutputData(heading))
	}
	return data
}
