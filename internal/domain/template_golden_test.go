package domain

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

type (
	templateFixture struct {
		ID                string         `json:"id"`
		Title             string         `json:"title"`
		Body              string         `json:"body"`
		Category          string         `json:"category"`
		Status            string         `json:"status"`
		Meta              map[string]any `json:"meta"`
		AgentInstructions string         `json:"agentInstructions"`
	}

	notebookFixture struct {
		ID       string   `json:"id"`
		Name     string   `json:"name"`
		ParentID *string  `json:"parentId"`
		Icon     *string  `json:"icon"`
		Order    *float64 `json:"order"`
	}

	templateGolden struct {
		BuiltinCount int               `json:"builtinCount"`
		Builtin      []templateFixture `json:"builtin"`
		Custom       []templateFixture `json:"custom"`
		Apply        []struct {
			TemplateID string `json:"templateId"`
			Options    struct {
				Now       string            `json:"now"`
				Tag       string            `json:"tag"`
				Status    string            `json:"status"`
				Fallback  *string           `json:"fallbackNotebook"`
				Default   *string           `json:"defaultNotebook"`
				Notebooks []notebookFixture `json:"notebooks"`
			} `json:"options"`
			Result struct {
				Title    string   `json:"title"`
				Body     string   `json:"body"`
				Tags     []string `json:"tags"`
				Notebook *string  `json:"notebookId"`
				Status   string   `json:"status"`
			} `json:"result"`
		} `json:"apply"`
		Render []struct{ Pattern, Now, Result string } `json:"renderTitle"`
		Strip  []struct{ Body, Result string }         `json:"stripInstructions"`
	}
)

func toDomainTemplates(items []templateFixture) []Template {
	out := make([]Template, len(items))
	for i, item := range items {
		out[i] = Template{ID: item.ID, Title: item.Title, Body: item.Body, Category: item.Category, Status: item.Status, Meta: item.Meta, AgentInstructions: item.AgentInstructions}
	}
	return out
}

func toDomainNotebooks(items []notebookFixture) []Notebook {
	out := make([]Notebook, len(items))
	for i, item := range items {
		out[i] = Notebook{ID: item.ID, Name: item.Name, ParentID: item.ParentID, Icon: item.Icon, Order: item.Order}
	}
	return out
}

func TestTemplatesGolden203Cases(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/golden/templates.json")
	if err != nil {
		t.Fatal(err)
	}
	var g templateGolden
	if err = json.Unmarshal(raw, &g); err != nil {
		t.Fatal(err)
	}
	if len(g.Builtin) != 35 || g.BuiltinCount != 35 {
		t.Fatalf("builtin count %d", len(g.Builtin))
	}
	all := append(toDomainTemplates(g.Builtin), toDomainTemplates(g.Custom)...)
	for i, c := range g.Apply {
		t.Run("apply/"+c.TemplateID+"/"+string(rune(i)), func(t *testing.T) {
			var tmpl *Template
			for j := range all {
				if all[j].ID == c.TemplateID {
					tmpl = &all[j]
					break
				}
			}
			if tmpl == nil {
				t.Fatal("template missing")
			}
			now, err := time.Parse(time.RFC3339Nano, c.Options.Now)
			if err != nil {
				t.Fatal(err)
			}
			draft := tmpl.Draft(TemplateOptions{
				Notebooks:        toDomainNotebooks(c.Options.Notebooks),
				FallbackNotebook: c.Options.Fallback,
				DefaultNotebook:  c.Options.Default,
				Tag:              c.Options.Tag,
				Status:           c.Options.Status,
				Now:              now,
			})
			if draft.Title != c.Result.Title || draft.Body != c.Result.Body || string(draft.Status) != c.Result.Status || !equalStrings(draft.Tags, c.Result.Tags) || !sameOptionalString(draft.NotebookID, c.Result.Notebook) {
				t.Fatalf("got title=%q body-match=%v tags=%v notebook=%v status=%q", draft.Title, draft.Body == c.Result.Body, draft.Tags, draft.NotebookID, draft.Status)
			}
		})
	}
	for _, c := range g.Render {
		now, err := time.Parse(time.RFC3339Nano, c.Now)
		if err != nil {
			t.Fatal(err)
		}
		if got := (Template{Meta: map[string]any{"title": c.Pattern}}).RenderTitle(now); got != c.Result {
			t.Errorf("render %q => %q want %q", c.Pattern, got, c.Result)
		}
	}
	for _, c := range g.Strip {
		if got := stripTemplateInstructions(c.Body); got != c.Result {
			t.Errorf("strip mismatch got %q want %q", got, c.Result)
		}
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
