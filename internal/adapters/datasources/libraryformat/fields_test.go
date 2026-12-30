package libraryformat_test

import (
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"
)

func TestNewFieldsRoundTrip(t *testing.T) {
	unread := true
	icon := "📚"
	order := 1.5
	l := domain.Library{
		Notebooks:   []domain.Notebook{{ID: "b", Name: "B", Icon: &icon, Order: &order}},
		Notes:       []domain.Note{{ID: "n", Title: "N", Body: "b", Tags: []string{}, Status: "Active", UpdatedAt: 1, AgentUnread: &unread, Published: &domain.Published{GistID: "g", URL: "u", UpdatedAt: 2}, Origin: &domain.NoteOrigin{Client: "Codex", Project: "api", Branch: "feat/a", Commit: "abcdef0", At: 3}}},
		Activity:    map[string]domain.DayActivity{"2026-05-14": {Created: 2, Edited: 3}},
		ActivityDay: "2026-05-14",
		ActivityIDs: []string{"n"},
	}
	data, err := libraryformat.MarshalLibrary(&l)
	if err != nil {
		t.Fatal(err)
	}
	var back domain.Library
	if err := libraryformat.UnmarshalLibrary(data, &back); err != nil {
		t.Fatal(err)
	}
	if back.Notes[0].AgentUnread == nil || !*back.Notes[0].AgentUnread || back.Notes[0].Published == nil || back.Notes[0].Published.GistID != "g" || back.Notebooks[0].Icon == nil || *back.Notebooks[0].Icon != "📚" || back.Notebooks[0].Order == nil || *back.Notebooks[0].Order != 1.5 || back.Activity["2026-05-14"].Edited != 3 || back.ActivityDay != "2026-05-14" || len(back.ActivityIDs) != 1 || back.Notes[0].Origin == nil || back.Notes[0].Origin.Project != "api" {
		t.Fatalf("round trip lost fields: %+v", back)
	}
}

func TestOldFixtureRoundTripByteForByte(t *testing.T) {
	raw := []byte(`{"notebooks":[{"id":"b","name":"B","parentId":null}],"notes":[{"id":"n","notebookId":"b","title":"T","body":"x","tags":[],"status":"Active","updatedAt":1}]}`)
	var l domain.Library
	if err := libraryformat.UnmarshalLibrary(raw, &l); err != nil {
		t.Fatal(err)
	}
	encoded, err := libraryformat.MarshalLibrary(&l)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != string(raw) {
		t.Fatalf("round trip = %s, want %s", encoded, raw)
	}
	files, _ := filepath.Glob(filepath.Join("..", "..", "..", "..", "testdata", "library", "*.json"))
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if libraryformat.ValidateJSON(data) != nil {
			continue
		}
		var original domain.Library
		if err := libraryformat.UnmarshalLibrary(data, &original); err != nil {
			t.Fatal(err)
		}
		re, err := libraryformat.MarshalLibrary(&original)
		if err != nil || libraryformat.ValidateJSON(re) != nil {
			t.Fatalf("%s did not survive round trip: %v", file, err)
		}
	}
}
