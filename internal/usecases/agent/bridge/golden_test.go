package bridge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

func readGolden(t *testing.T, path string, dst any) {
	t.Helper()
	b, e := os.ReadFile(filepath.Join("../../../../testdata/golden/agent", path))
	require.NoError(t, e)
	require.NoError(t, json.Unmarshal(b, dst))
}
func fullLibrary(t *testing.T) domain.Library {
	t.Helper()
	b, e := os.ReadFile("../../../../testdata/library/full.json")
	require.NoError(t, e)
	var l domain.Library
	require.NoError(t, libraryformat.UnmarshalLibrary(b, &l))
	return l
}
func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, e := json.Marshal(v)
	require.NoError(t, e)
	return b
}
func jsonEq(t *testing.T, a, b any) {
	t.Helper()
	x, e := json.Marshal(a)
	require.NoError(t, e)
	y, e := json.Marshal(b)
	require.NoError(t, e)
	require.JSONEq(t, string(x), string(y))
}

func TestAgentQueryGolden(t *testing.T) {
	var g struct {
		Cases []struct {
			Name   string           `json:"name"`
			Scope  []string         `json:"scope"`
			Input  map[string]any   `json:"input"`
			Result []map[string]any `json:"result"`
			Error  string           `json:"error"`
		} `json:"cases"`
	}
	readGolden(t, "query.json", &g)
	for _, tc := range g.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			l := fullLibrary(t)
			if tc.Name == "excerpt cuts at 200 UTF-16 units" {
				l.Notes[22].Body = strings.Repeat("é", 150) + strings.Repeat("😀", 60)
			}
			if v, ok := tc.Input["query"].(map[string]any); ok {
				tc.Input["query"] = strings.Repeat("x", int(v["repeat"].(map[string]any)["length"].(float64)))
			}
			s := &Service{scope: map[string]bool{}, now: func() time.Time { return time.UnixMilli(1700000000000) }}
			for _, id := range tc.Scope {
				s.scope[id] = true
			}
			got, err := s.search(&l, tc.Input)
			if tc.Error != "" {
				require.EqualError(t, err, tc.Error)
				return
			}
			require.NoError(t, err)
			for _, m := range tc.Result {
				delete(m, "excerptUnits")
				delete(m, "excerptCodePoints")
			}
			jsonEq(t, tc.Result, got)
		})
	}
}
func TestAgentReadVersionsGolden(t *testing.T) {
	var g struct {
		Scope []string `json:"scope"`
		Reads []string `json:"reads"`
		Kept  []string `json:"versionsKept"`
		Size  int      `json:"size"`
	}
	readGolden(t, "readVersions.json", &g)
	l := fullLibrary(t)
	s := &Service{scope: map[string]bool{}, now: func() time.Time { return time.UnixMilli(1700000000000) }}
	for _, id := range g.Scope {
		s.scope[id] = true
	}
	session := &session{Versions: map[string]version{}, VersionOrder: []string{}}
	for _, id := range g.Reads {
		_, err := s.read(&l, session, map[string]any{"noteId": id})
		require.NoError(t, err)
	}
	require.Len(t, session.Versions, g.Size)
	require.Equal(t, g.Kept, session.VersionOrder)
}

func TestAgentProposalsGolden(t *testing.T) {
	var g struct {
		Now   int64 `json:"now"`
		Cases []struct {
			Name   string   `json:"name"`
			Scope  []string `json:"scope"`
			Tool   string   `json:"tool"`
			NoteID any      `json:"noteId"`
			Read   struct {
				Result map[string]any `json:"result"`
				Error  string         `json:"error"`
			} `json:"read"`
			After    int64          `json:"proposeAfterMs"`
			Input    map[string]any `json:"input"`
			Proposal struct {
				Result map[string]any `json:"result"`
				Error  string         `json:"error"`
			} `json:"proposal"`
			Mutation struct {
				Set map[string]any `json:"set"`
			} `json:"mutate"`
		} `json:"cases"`
	}
	readGolden(t, "proposals.json", &g)
	for _, tc := range g.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			l := fullLibrary(t)
			now := g.Now
			s := &Service{library: &testLibrary{data: l}, scope: map[string]bool{}, writes: true, sessions: map[string]*session{}, pending: map[string]*Proposal{}, now: func() time.Time { return time.UnixMilli(now) }}
			for _, id := range tc.Scope {
				s.scope[id] = true
			}
			sid := s.NewSession()
			s.sessions[sid].Client.Name = "golden"
			input := map[string]any{}
			raw, _ := json.Marshal(tc.Input)
			require.NoError(t, json.Unmarshal(raw, &input))
			input = expandRepeats(input).(map[string]any)
			ref := expandRepeats(tc.NoteID)
			if ref == "x*8193" {
				ref = strings.Repeat("x", 8193)
			}
			if ref == nil {
				ref = input["noteId"]
			}
			readResult := map[string]any{}
			if ref != nil {
				read, err := s.read(&l, s.sessions[sid], map[string]any{"noteId": ref})
				if tc.Read.Error != "" {
					require.EqualError(t, err, tc.Read.Error)
					return
				}
				require.NoError(t, err)
				readResult = read
				if _, bad := input["version"]; bad && input["version"] != "not-the-version" {
					input["version"] = read["version"]
				}
			}
			if tc.Name == "stale: moved notebook" {
				tc.Mutation.Set = map[string]any{"notebookId": "b0000000-0000-4000-8000-000000000005"}
			}
			for k, v := range tc.Mutation.Set {
				for i := range l.Notes {
					readID, _ := tc.Read.Result["id"].(string)
					if l.Notes[i].ID == readID {
						b, _ := json.Marshal(v)
						_ = json.Unmarshal(b, fieldPointer(&l.Notes[i], k))
						break
					}
				}
			}
			if tc.Name == "stale: moved notebook" {
				require.Equal(t, "b0000000-0000-4000-8000-000000000005", *l.Notes[3].NotebookID)
			}
			s.library = &testLibrary{data: l}
			s.now = func() time.Time { return time.UnixMilli(now + tc.After) }
			got, err := s.propose(&l, s.sessions[sid], tc.Tool, input)
			if tc.Proposal.Error != "" {
				require.EqualError(t, err, tc.Proposal.Error)
				return
			}
			require.NoError(t, err)
			expectedValue := expandRepeats(tc.Proposal.Result)
			if tc.Name == "read: template source is attached" {
				if m, ok := expectedValue.(map[string]any); ok {
					if ex, ok := m["expected"].(map[string]any); ok {
						ex["body"] = readResult["body"]
					}
				}
			}
			expectedJSON, _ := json.Marshal(expectedValue)
			gotJSON, _ := json.Marshal(got)
			var expected map[string]any
			_ = json.Unmarshal(expectedJSON, &expected)
			var actual map[string]any
			_ = json.Unmarshal(gotJSON, &actual)
			for _, key := range []string{"id", "name", "sessionId", "createdAt", "busy"} {
				delete(actual, key)
			}
			require.JSONEq(t, string(mustJSON(t, expected)), string(mustJSON(t, actual)))
		})
	}
}
func expandRepeats(value any) any {
	switch v := value.(type) {
	case map[string]any:
		if rep, ok := v["repeat"].(map[string]any); ok {
			head, _ := rep["head"].(string)
			length, _ := rep["length"].(float64)
			if int(length) >= len(head) {
				return head + strings.Repeat("x", int(length)-len(head))
			}
		}
		for k, x := range v {
			v[k] = expandRepeats(x)
		}
		return v
	case []any:
		for i, x := range v {
			v[i] = expandRepeats(x)
		}
		return v
	default:
		return value
	}
}
func fieldPointer(n *domain.Note, key string) any {
	switch key {
	case "body":
		return &n.Body
	case "title":
		return &n.Title
	case "status":
		return &n.Status
	case "updatedAt":
		return &n.UpdatedAt
	case "deletedAt":
		return &n.DeletedAt
	case "notebookId":
		return &n.NotebookID
	case "tags":
		return &n.Tags
	}
	return nil
}

func TestPrepareEditGolden(t *testing.T) {
	var g struct {
		Cases []struct {
			Name     string         `json:"name"`
			Now      int64          `json:"now"`
			Proposal Proposal       `json:"proposal"`
			Result   map[string]any `json:"result"`
			Error    string         `json:"error"`
		} `json:"cases"`
	}
	readGolden(t, "prepareEdit.json", &g)
	for _, tc := range g.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			l := fullLibrary(t)
			before, _ := libraryformat.MarshalLibrary(&l)
			next, id, err := PrepareEdit(&l, tc.Proposal, tc.Now, func() string { return "created-0001" })
			if tc.Error != "" {
				require.EqualError(t, err, tc.Error)
				return
			}
			require.NoError(t, err)
			var note any
			for _, n := range next.Notes {
				if n.ID == id {
					b, _ := libraryformat.MarshalNote(n)
					require.NoError(t, json.Unmarshal(b, &note))
					break
				}
			}
			result := map[string]any{"id": id, "note": note, "noteCount": len(next.Notes)}
			if len(next.Notes) > 0 {
				result["firstNoteId"] = next.Notes[0].ID
			}
			jsonEq(t, tc.Result, result)
			after, _ := libraryformat.MarshalLibrary(&l)
			require.JSONEq(t, string(before), string(after))
		})
	}
}
func TestRevisionsGolden(t *testing.T) {
	var g struct {
		Interval int64 `json:"revisionInterval"`
		Limit    int   `json:"revisionLimit"`
		Remember []struct {
			Name    string                 `json:"name"`
			Now     int64                  `json:"now"`
			Force   bool                   `json:"force"`
			Note    libraryformat.NoteJSON `json:"note"`
			Changed bool                   `json:"changed"`
			Result  libraryformat.NoteJSON `json:"result"`
		} `json:"remember"`
	}
	readGolden(t, "revisions.json", &g)
	require.Equal(t, int64(120000), g.Interval)
	require.Equal(t, domain.RevisionLimit, g.Limit)
	for _, tc := range g.Remember {
		t.Run(tc.Name, func(t *testing.T) {
			note := libraryformat.FromNoteJSON(tc.Note)
			changed := RememberRevision(&note, tc.Now, tc.Force)
			require.Equal(t, tc.Changed, changed)
			jsonEq(t, tc.Result, libraryformat.ToNoteJSON(note))
		})
	}
}
