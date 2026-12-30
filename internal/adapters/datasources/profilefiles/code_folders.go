package profilefiles

import (
	"encoding/json"
	"errors"

	"dotnote/internal/domain"
)

type codeFoldersDocument struct {
	Folders map[string]string `json:"folders"`
}

func DecodeCodeFolders(data []byte) (domain.CodeFolders, error) {
	if len(data) == 0 {
		return domain.CodeFolders{}, nil
	}
	var document codeFoldersDocument
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, err
	}
	for notebookID, folder := range document.Folders {
		if notebookID == "" || folder == "" {
			return nil, errors.New("invalid code folder")
		}
	}
	if document.Folders == nil {
		document.Folders = map[string]string{}
	}
	return domain.CodeFolders(document.Folders), nil
}

func EncodeCodeFolders(folders domain.CodeFolders) ([]byte, error) {
	return json.Marshal(codeFoldersDocument{Folders: map[string]string(folders)})
}
