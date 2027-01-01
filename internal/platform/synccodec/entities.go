package synccodec

import (
	"encoding/json"
	"reflect"

	"dotnote/internal/domain"
)

func EncodeNotebook(book domain.Notebook) ([]byte, error) {
	if !validStrings(book) {
		return nil, ErrInvalid
	}
	return encode(KindNotebook, book.ID, notebookData{Name: book.Name, ParentID: book.ParentID, Icon: book.Icon, Order: book.Order})
}

func DecodeNotebook(raw []byte, expectedID string) (domain.Notebook, error) {
	var data notebookData
	if err := decode(raw, KindNotebook, expectedID, &data); err != nil {
		return domain.Notebook{}, err
	}
	return domain.Notebook{ID: expectedID, Name: data.Name, ParentID: data.ParentID, Icon: data.Icon, Order: data.Order}, nil
}

func EncodeTemplate(template domain.Template) ([]byte, error) {
	if !validStrings(template) {
		return nil, ErrInvalid
	}
	encodedMeta, err := json.Marshal(template.Meta)
	if err != nil {
		return nil, ErrInvalid
	}
	var decodedMeta map[string]any
	if json.Unmarshal(encodedMeta, &decodedMeta) != nil || !reflect.DeepEqual(template.Meta, decodedMeta) {
		return nil, ErrInvalid
	}
	return encode(KindTemplate, template.ID, templateData{Title: template.Title, Body: template.Body, Category: template.Category, Status: template.Status, Meta: template.Meta, AgentInstructions: template.AgentInstructions})
}

func DecodeTemplate(raw []byte, expectedID string) (domain.Template, error) {
	var data templateData
	if err := decode(raw, KindTemplate, expectedID, &data); err != nil {
		return domain.Template{}, err
	}
	if !losslessTemplateMeta(raw, data.Meta) {
		return domain.Template{}, ErrInvalid
	}
	return domain.Template{ID: expectedID, Title: data.Title, Body: data.Body, Category: data.Category, Status: data.Status, Meta: data.Meta, AgentInstructions: data.AgentInstructions}, nil
}
