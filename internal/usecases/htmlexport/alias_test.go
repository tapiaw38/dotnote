package htmlexport

import (
	"strings"
	"testing"
)

type aliasAttachments struct {
	data map[string][]byte
	real map[string]string
}

func (a aliasAttachments) Resolve(id string) (string, bool, error) {
	if stored, ok := a.real[id]; ok {
		return stored, true, nil
	}
	return id, false, nil
}

func (a aliasAttachments) Read(id string) ([]byte, error) {
	return a.data[id], nil
}

func TestHTMLExportUsesAliasedJPEG(t *testing.T) {
	source := strings.Repeat("a", 64) + ".png"
	stored := strings.Repeat("b", 64) + ".jpg"
	svc := renderer{aliasAttachments{data: map[string][]byte{stored: []byte("JPEGDATA")}, real: map[string]string{source: stored}}}
	page := Page{ID: "a0000000-0000-4000-8000-000000000001", Title: "Note", HTML: `<p><img src="/media/` + source + `" alt="x"></p>`}
	html, err := svc.renderPage(page, []Page{page})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, "data:image/jpeg;base64,") {
		t.Fatalf("jpeg not embedded: %s", html)
	}
}
