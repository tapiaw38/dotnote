package wailsadapter

import "testing"

func TestDialogAPIRequiresRuntimeAndHonorsProfileAccess(t *testing.T) {
	api := NewDialogAPI()
	if _, err := api.ChooseFile(ChooseFileRequest{}); err == nil {
		t.Fatal("dialog was opened before Wails startup")
	}
	locked := newDialogAPI(&profileAccess{unavailable: true})
	if _, err := locked.ChooseDirectory(); err == nil {
		t.Fatal("dialog allowed without profile access")
	}
}
func TestDialogFilterConversion(t *testing.T) {
	got := filters([]DialogFilter{{Name: "Markdown", Pattern: "*.md;*.markdown"}, {Name: "", Pattern: "*.txt"}, {Name: "ignored", Pattern: ""}})
	if len(got) != 1 || got[0].DisplayName != "Markdown" || got[0].Pattern != "*.md;*.markdown" {
		t.Fatalf("filters=%+v", got)
	}
}
