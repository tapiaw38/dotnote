package synccodec

import (
	"errors"
	"testing"

	"dotnote/internal/domain"
)

func TestPeekReadsKindAndID(t *testing.T) {
	raw, err := EncodeNote(domain.Note{ID: "n1", Title: "t", Body: "b", Status: domain.NoteStatusActive})
	if err != nil {
		t.Fatal(err)
	}
	kind, id, err := Peek(raw)
	if err != nil || kind != KindNote || id != "n1" {
		t.Fatalf("%s %s %v", kind, id, err)
	}
	if _, _, err := Peek([]byte(`{"format":2,"kind":"note","id":"n1","data":{}}`)); !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("format: %v", err)
	}
	if _, _, err := Peek([]byte(`{"format":1,"kind":"note","id":""}`)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("id: %v", err)
	}
}
