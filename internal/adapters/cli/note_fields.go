package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"dotnote/internal/platform/notelink"
	"dotnote/internal/usecases/library"
)

const noteFieldChoices = "id, title, link, notebookId, status, tags, createdAt, updatedAt"

func noteFields(option string) ([]string, error) {
	if option == "" {
		return nil, nil
	}
	fields := strings.Split(option, ",")
	seen := map[string]bool{}
	for index, field := range fields {
		field = strings.TrimSpace(field)
		switch field {
		case "id", "title", "link", "notebookId", "status", "tags", "createdAt", "updatedAt":
		default:
			return nil, commandError{message: "Unknown note field: " + singleLine(field) + ". Choose from " + noteFieldChoices + ".", code: 2}
		}
		if seen[field] {
			return nil, commandError{message: "Repeated note field: " + field + ".", code: 2}
		}
		seen[field] = true
		fields[index] = field
	}
	return fields, nil
}

func noteLink(id string) string {
	if target, valid := notelink.Parse("dotnote:" + id); valid {
		return target.String()
	}
	return ""
}

func noteMetadata(note library.NoteOutputData) map[string]any {
	return map[string]any{
		"id":         note.ID,
		"title":      note.Title,
		"link":       noteLink(note.ID),
		"notebookId": note.NotebookID,
		"status":     note.Status,
		"tags":       append([]string{}, note.Tags...),
		"createdAt":  note.CreatedAt,
		"updatedAt":  note.UpdatedAt,
	}
}

func fieldText(value any) (string, error) {
	switch value := value.(type) {
	case string:
		return singleLine(value), nil
	case *string:
		if value == nil {
			return "", nil
		}
		return singleLine(*value), nil
	}
	encoded, err := json.Marshal(value)
	if string(encoded) == "null" {
		return "", err
	}
	return escapeJSONControls(string(encoded)), err
}

func (r runner) listFields(notes []library.NoteOutputData, fields []string, jsonOutput bool) error {
	if jsonOutput {
		results := make([]map[string]any, 0, len(notes))
		for _, note := range notes {
			data := noteMetadata(note)
			row := make(map[string]any, len(fields))
			for _, field := range fields {
				row[field] = data[field]
			}
			results = append(results, row)
		}
		return r.json(map[string]any{"notes": results})
	}
	for _, note := range notes {
		data := noteMetadata(note)
		row := make([]string, len(fields))
		for index, field := range fields {
			text, err := fieldText(data[field])
			if err != nil {
				return err
			}
			row[index] = text
		}
		if _, err := fmt.Fprintln(r.out, strings.Join(row, "\t")); err != nil {
			return err
		}
	}
	return nil
}
