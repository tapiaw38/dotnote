package libraryformat

import (
	"encoding/json"
	"errors"
	"math"
	"strings"

	"dotnote/internal/domain"
)

func ValidateJSON(data []byte) error {
	var root map[string]json.RawMessage
	if json.Unmarshal(data, &root) != nil || root == nil {
		return errors.New("Invalid notes file")
	}
	var books []map[string]json.RawMessage
	var notes []map[string]json.RawMessage
	if decode(root["notebooks"], &books) != nil || books == nil || decode(root["notes"], &notes) != nil || notes == nil {
		return errors.New("Invalid notes file")
	}
	bookIDs := map[string]bool{}
	parents := map[string]*string{}
	for _, b := range books {
		id, iok := str(b["id"])
		_, nok := str(b["name"])
		parent, pok := nullableString(b["parentId"])
		if b == nil || !iok || !nok || !pok || bookIDs[id] {
			return errors.New("Invalid notebook")
		}
		bookIDs[id] = true
		parents[id] = parent
	}
	checked := map[string]bool{"": true}
	for id := range parents {
		trail := map[string]bool{}
		cursor := id
		for !checked[cursor] {
			parent, ok := parents[cursor]
			if !ok {
				return errors.New("Notebook parent missing")
			}
			if trail[cursor] {
				return errors.New("Notebook cycle")
			}
			trail[cursor] = true
			if parent == nil {
				cursor = ""
			} else {
				cursor = *parent
			}
		}
		for item := range trail {
			checked[item] = true
		}
	}
	noteIDs := map[string]bool{}
	for _, n := range notes {
		id, iok := str(n["id"])
		notebook, bok := nullableString(n["notebookId"])
		_, tok := str(n["title"])
		_, bodyok := str(n["body"])
		status, sok := str(n["status"])
		_, uok := finite(n["updatedAt"])
		var tags []json.RawMessage
		tagok := decode(n["tags"], &tags) == nil && tags != nil
		if tagok {
			for _, tag := range tags {
				if _, ok := str(tag); !ok {
					tagok = false
					break
				}
			}
		}
		validStatus := domain.NoteStatus(status).Valid()
		if n == nil || !iok || noteIDs[id] || !bok || notebook != nil && !bookIDs[*notebook] || !tok || !bodyok || !tagok || !sok || !validStatus || !uok {
			return errors.New("Invalid note")
		}
		noteIDs[id] = true
		if v, exists := n["pinned"]; exists {
			if _, ok := boolean(v); !ok {
				return errors.New("Invalid note")
			}
		}
		if v, exists := n["sourceTemplateId"]; exists {
			if _, ok := str(v); !ok {
				return errors.New("Invalid template reference")
			}
		}
		if v, exists := n["createdAt"]; exists {
			if _, ok := finite(v); !ok {
				return errors.New("Invalid creation date")
			}
		}
		if v, exists := n["deletedAt"]; exists {
			if _, ok := finite(v); !ok {
				return errors.New("Invalid trash date")
			}
		}
		if v, exists := n["revisions"]; exists {
			var revisions []map[string]json.RawMessage
			if decode(v, &revisions) != nil || revisions == nil || len(revisions) > domain.RevisionLimit {
				return errors.New("Invalid note revision")
			}
			for _, r := range revisions {
				_, a := str(r["title"])
				_, b := str(r["body"])
				_, c := finite(r["updatedAt"])
				_, d := finite(r["savedAt"])
				if r == nil || !a || !b || !c || !d {
					return errors.New("Invalid note revision")
				}
			}
		}
	}
	if raw, exists := root["templates"]; exists {
		var templates []map[string]json.RawMessage
		seen := map[string]bool{}
		if decode(raw, &templates) != nil || templates == nil {
			return errors.New("Invalid template")
		}
		for _, t := range templates {
			id, a := str(t["id"])
			title, b := str(t["title"])
			_, c := str(t["body"])
			if t == nil || !a || seen[id] || !b || strings.TrimSpace(title) == "" || !c {
				return errors.New("Invalid template")
			}
			seen[id] = true
		}
	}
	return nil
}

func decode(raw json.RawMessage, target any) error {
	if len(raw) == 0 {
		return errors.New("missing")
	}
	return json.Unmarshal(raw, target)
}
func str(raw json.RawMessage) (string, bool) {
	var v string
	if json.Unmarshal(raw, &v) != nil || string(raw) == "null" {
		return "", false
	}
	return v, true
}
func nullableString(raw json.RawMessage) (*string, bool) {
	if len(raw) == 0 {
		return nil, false
	}
	if string(raw) == "null" {
		return nil, true
	}
	v, ok := str(raw)
	return &v, ok
}
func finite(raw json.RawMessage) (float64, bool) {
	var v float64
	if len(raw) == 0 || string(raw) == "null" || json.Unmarshal(raw, &v) != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}
func boolean(raw json.RawMessage) (bool, bool) {
	var v bool
	if json.Unmarshal(raw, &v) != nil || string(raw) == "null" {
		return false, false
	}
	return v, true
}
