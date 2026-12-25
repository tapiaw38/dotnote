package search

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/domain"
)

type goldenFile struct {
	Cases []struct {
		Fixture string   `json:"fixture"`
		Name    string   `json:"name"`
		Options Options  `json:"options"`
		IDs     []string `json:"ids"`
	} `json:"cases"`
}

func TestSearchGolden(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "golden", "search.json"))
	if err != nil {
		t.Fatal(err)
	}
	var golden goldenFile
	if err := json.Unmarshal(data, &golden); err != nil {
		t.Fatal(err)
	}
	libraries := map[string]*domain.Library{}
	for _, tc := range golden.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			library := libraries[tc.Fixture]
			if library == nil {
				raw, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", tc.Fixture))
				if err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(raw, &library); err != nil {
					t.Fatal(err)
				}
				libraries[tc.Fixture] = library
			}
			actual := VisibleNotes(library, tc.Options)
			ids := make([]string, len(actual))
			for i, n := range actual {
				ids[i] = n.ID
			}
			if len(ids) != len(tc.IDs) {
				t.Fatalf("got %d ids %v, want %d %v", len(ids), ids, len(tc.IDs), tc.IDs)
			}
			for i := range ids {
				if ids[i] != tc.IDs[i] {
					t.Fatalf("ids[%d]=%s, want %s; got %v", i, ids[i], tc.IDs[i], ids)
				}
			}
		})
	}
}

func TestIsUnreadQualifier(t *testing.T) {
	unread := true
	lib := &domain.Library{Notes: []domain.Note{
		{ID: "a", Title: "One", Body: "x", Tags: []string{}, Status: "Active", UpdatedAt: 2, AgentUnread: &unread},
		{ID: "b", Title: "Two", Body: "x", Tags: []string{}, Status: "Active", UpdatedAt: 1},
	}}
	got := VisibleNotes(lib, Options{Search: "is:unread"})
	if len(got) != 1 || got[0].ID != "a" {
		t.Fatalf("get = %+v", got)
	}
	if got := VisibleNotes(lib, Options{Search: "-is:unread"}); len(got) != 1 || got[0].ID != "b" {
		t.Fatalf("negated = %+v", got)
	}
}
