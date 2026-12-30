package profilefiles

import (
	"encoding/json"

	"dotnote/internal/domain"
)

type codeEditorDocument struct {
	Editor   string `json:"editor"`
	Terminal string `json:"terminal"`
	Command  string `json:"command"`
}

func DecodeCodeEditor(data []byte) (domain.CodeEditorSettings, error) {
	var document codeEditorDocument
	if len(data) > 0 {
		if err := json.Unmarshal(data, &document); err != nil {
			return domain.CodeEditorSettings{}, err
		}
	}
	return domain.CodeEditorSettings{Editor: document.Editor, Terminal: document.Terminal, Command: document.Command}, nil
}

func EncodeCodeEditor(settings domain.CodeEditorSettings) ([]byte, error) {
	return json.Marshal(codeEditorDocument{Editor: settings.Editor, Terminal: settings.Terminal, Command: settings.Command})
}
