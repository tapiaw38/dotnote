package library

import (
	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"
	"encoding/json"

	_ "modernc.org/sqlite"
)

type rawExtras struct {
	library   map[string]json.RawMessage
	notes     map[string]json.RawMessage
	notebooks map[string]json.RawMessage
	templates map[string]json.RawMessage
}

type rawLibrary struct {
	raw          []byte
	lib          domain.Library
	extras       rawExtras
	noteJSON     map[string]json.RawMessage
	bookJSON     map[string]json.RawMessage
	tmplJSON     map[string]json.RawMessage
	hasTemplates bool
}

func parseRawLibrary(raw []byte) (rawLibrary, error) {
	if err := libraryformat.ValidateJSON(raw); err != nil {
		return rawLibrary{}, err
	}
	var lib domain.Library
	if err := libraryformat.UnmarshalLibrary(raw, &lib); err != nil {
		return rawLibrary{}, err
	}
	var root map[string]json.RawMessage
	if err := json.Unmarshal(raw, &root); err != nil {
		return rawLibrary{}, err
	}
	knownRoot := map[string]bool{"notebooks": true, "notes": true, "templates": true, "activity": true, "activityDay": true, "activityIds": true}
	extras := rawExtras{library: map[string]json.RawMessage{}, notes: map[string]json.RawMessage{}, notebooks: map[string]json.RawMessage{}, templates: map[string]json.RawMessage{}}
	for key, value := range root {
		if !knownRoot[key] {
			extras.library[key] = value
		}
	}
	noteJSON := map[string]json.RawMessage{}
	for _, rawNote := range rawArray(root["notes"]) {
		var obj map[string]json.RawMessage
		if json.Unmarshal(rawNote, &obj) != nil {
			continue
		}
		id, _ := decodeRawString(obj["id"])
		noteJSON[id] = rawNote
		extra := map[string]json.RawMessage{}
		knownNote := map[string]bool{"id": true, "notebookId": true, "title": true, "body": true, "tags": true, "status": true, "updatedAt": true, "pinned": true, "sourceTemplateId": true, "createdAt": true, "deletedAt": true, "agentUnread": true, "published": true, "order": true, "revisions": true, "conflictCopy": true}
		for k, v := range obj {
			if !knownNote[k] {
				extra[k] = v
			}
		}
		if len(extra) > 0 {
			extras.notes[id], _ = json.Marshal(extra)
		}
	}
	bookJSON := map[string]json.RawMessage{}
	for _, rawBook := range rawArray(root["notebooks"]) {
		var obj map[string]json.RawMessage
		if json.Unmarshal(rawBook, &obj) != nil {
			continue
		}
		id, _ := decodeRawString(obj["id"])
		bookJSON[id] = rawBook
		extra := map[string]json.RawMessage{}
		knownBook := map[string]bool{"id": true, "name": true, "parentId": true, "icon": true, "order": true}
		for k, v := range obj {
			if !knownBook[k] {
				extra[k] = v
			}
		}
		if len(extra) > 0 {
			extras.notebooks[id], _ = json.Marshal(extra)
		}
	}
	tmplJSON := map[string]json.RawMessage{}
	for _, rawTmpl := range rawArray(root["templates"]) {
		var obj map[string]json.RawMessage
		if json.Unmarshal(rawTmpl, &obj) != nil {
			continue
		}
		id, _ := decodeRawString(obj["id"])
		tmplJSON[id] = rawTmpl
		extra := map[string]json.RawMessage{}
		knownTmpl := map[string]bool{"id": true, "title": true, "body": true, "category": true, "status": true, "meta": true, "agentInstructions": true}
		for k, v := range obj {
			if !knownTmpl[k] {
				extra[k] = v
			}
		}
		if len(extra) > 0 {
			extras.templates[id], _ = json.Marshal(extra)
		}
	}
	_, hasTemplates := root["templates"]
	return rawLibrary{raw: raw, lib: lib, extras: extras, noteJSON: noteJSON, bookJSON: bookJSON, tmplJSON: tmplJSON, hasTemplates: hasTemplates}, nil
}

func rawArray(raw json.RawMessage) []json.RawMessage {
	if len(raw) == 0 {
		return nil
	}
	var list []json.RawMessage
	if json.Unmarshal(raw, &list) != nil {
		return nil
	}
	return list
}

func decodeRawString(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 {
		return "", false
	}
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return "", false
	}
	return s, true
}
