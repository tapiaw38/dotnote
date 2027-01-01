package synccodec

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"dotnote/internal/domain"
)

func ptr[T any](v T) *T { return &v }

func TestRoundTripAndGolden(t *testing.T) {
	note := domain.Note{ID: "n", NotebookID: ptr("b"), Title: "日本語", Body: "a\r\nb", Tags: []string{"z", "a"}, Status: domain.NoteStatusActive, UpdatedAt: 4, Pinned: ptr(true), SourceTemplateID: ptr("t"), CreatedAt: ptr(1.0), DeletedAt: ptr(2.0), AgentUnread: ptr(true), Published: &domain.Published{GistID: "g", URL: "u", UpdatedAt: 3}, Order: ptr(5.0), Revisions: []domain.Revision{{Title: "secret"}}, ConflictCopy: true, Origin: &domain.NoteOrigin{Client: "c", Project: "p", Branch: "b", Commit: "h", At: 7}}
	book := domain.Notebook{ID: "b", Name: "book", ParentID: ptr("p"), Icon: ptr("i"), Order: ptr(2.0)}
	template := domain.Template{ID: "t", Title: "title", Body: "body", Category: "category", Status: "status", Meta: map[string]any{"z": "last", "a": float64(2)}, AgentInstructions: "instructions"}
	t.Run("note", func(t *testing.T) {
		raw, err := EncodeNote(note)
		if err != nil {
			t.Fatal(err)
		}
		want := `{"format":1,"kind":"note","id":"n","data":{"notebook_id":"b","title":"日本語","body":"a\r\nb","tags":["z","a"],"status":"Active","updated_at":4,"pinned":true,"source_template_id":"t","created_at":1,"deleted_at":2,"published":{"gist_id":"g","url":"u","updated_at":3},"order":5,"conflict_copy":true,"origin":{"client":"c","project":"p","branch":"b","commit":"h","at":7}}}`
		if string(raw) != want {
			t.Fatalf("golden mismatch: %s", raw)
		}
		decoded, err := DecodeNote(raw, "n")
		if err != nil || !domain.SyncNoteEqual(note, decoded) || decoded.AgentUnread != nil || decoded.Revisions != nil {
			t.Fatalf("%+v %v", decoded, err)
		}
	})
	t.Run("notebook", func(t *testing.T) {
		raw, err := EncodeNotebook(book)
		if err != nil {
			t.Fatal(err)
		}
		want := `{"format":1,"kind":"notebook","id":"b","data":{"name":"book","parent_id":"p","icon":"i","order":2}}`
		if string(raw) != want {
			t.Fatalf("golden mismatch: %s", raw)
		}
		decoded, err := DecodeNotebook(raw, "b")
		if err != nil || !domain.SyncNotebookEqual(book, decoded) {
			t.Fatalf("%+v %v", decoded, err)
		}
	})
	t.Run("template", func(t *testing.T) {
		raw, err := EncodeTemplate(template)
		if err != nil {
			t.Fatal(err)
		}
		want := `{"format":1,"kind":"template","id":"t","data":{"title":"title","body":"body","category":"category","status":"status","meta":{"a":2,"z":"last"},"agent_instructions":"instructions"}}`
		if string(raw) != want {
			t.Fatalf("golden mismatch: %s", raw)
		}
		decoded, err := DecodeTemplate(raw, "t")
		if err != nil || !domain.SyncTemplateEqual(template, decoded) {
			t.Fatalf("%+v %v", decoded, err)
		}
	})
	for name, note := range map[string]domain.Note{"empty optional": {ID: "n", Status: domain.NoteStatusActive}} {
		t.Run(name, func(t *testing.T) {
			raw, err := EncodeNote(note)
			if err != nil {
				t.Fatal(err)
			}
			got, err := DecodeNote(raw, note.ID)
			if err != nil || !domain.SyncNoteEqual(note, got) {
				t.Fatalf("%+v %v", got, err)
			}
		})
	}
	for _, book := range []domain.Notebook{{ID: "b"}} {
		raw, err := EncodeNotebook(book)
		if err != nil {
			t.Fatal(err)
		}
		got, err := DecodeNotebook(raw, book.ID)
		if err != nil || !domain.SyncNotebookEqual(book, got) {
			t.Fatalf("%+v %v", got, err)
		}
	}
	for _, template := range []domain.Template{{ID: "t"}} {
		raw, err := EncodeTemplate(template)
		if err != nil {
			t.Fatal(err)
		}
		got, err := DecodeTemplate(raw, template.ID)
		if err != nil || !domain.SyncTemplateEqual(template, got) {
			t.Fatalf("%+v %v", got, err)
		}
	}
}

func TestRejectInvalid(t *testing.T) {
	raw, err := EncodeNote(domain.Note{ID: "n", Status: domain.NoteStatusActive})
	if err != nil {
		t.Fatal(err)
	}
	tests := map[string]struct {
		data []byte
		id   string
		want error
	}{
		"future":       {[]byte(`{"format":2,"new_field":true}`), "n", ErrUnsupportedFormat},
		"wrong id":     {raw, "other", ErrIdentityMismatch},
		"unknown":      {bytes.Replace(raw, []byte(`"data":{`), []byte(`"data":{"extra":1,`), 1), "n", ErrInvalid},
		"missing":      {bytes.Replace(raw, []byte(`"title":"",`), nil, 1), "n", ErrInvalid},
		"trailing":     {append(bytes.Clone(raw), []byte(` {}`)...), "n", ErrInvalid},
		"utf8":         {append(bytes.Clone(raw), 0xff), "n", ErrInvalid},
		"duplicate":    {bytes.Replace(raw, []byte(`"title":""`), []byte(`"title":"","title":""`), 1), "n", ErrInvalid},
		"wrong kind":   {bytes.Replace(raw, []byte(`"kind":"note"`), []byte(`"kind":"other"`), 1), "n", ErrIdentityMismatch},
		"wrong status": {bytes.Replace(raw, []byte(`"status":"Active"`), []byte(`"status":"bad"`), 1), "n", ErrInvalid},
		"null body":    {bytes.Replace(raw, []byte(`"body":""`), []byte(`"body":null`), 1), "n", ErrInvalid},
		"unknown case": {bytes.Replace(raw, []byte(`"title":""`), []byte(`"Title":""`), 1), "n", ErrInvalid},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := DecodeNote(test.data, test.id)
			if !errors.Is(err, test.want) {
				t.Fatalf("got %v", err)
			}
		})
	}
	if _, err := EncodeNote(domain.Note{ID: "n", Status: domain.NoteStatusActive, Body: strings.Repeat("x", domain.MaxNoteBytes+1)}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
}

func TestEncodeRejectsLossyTemplateMetadata(t *testing.T) {
	_, err := EncodeTemplate(domain.Template{ID: "t", Meta: map[string]any{"number": int64(9007199254740993)}})
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected invalid metadata, got %v", err)
	}
	raw := []byte(`{"format":1,"kind":"template","id":"t","data":{"title":"","body":"","category":"","status":"","meta":{"number":9007199254740993},"agent_instructions":""}}`)
	_, err = DecodeTemplate(raw, "t")
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected invalid numeric metadata, got %v", err)
	}
}

func TestCodecCoversDomainFields(t *testing.T) {
	tests := []struct {
		domainType, codecType reflect.Type
		excluded              map[string]bool
	}{
		{reflect.TypeOf(domain.Note{}), reflect.TypeOf(noteData{}), map[string]bool{"ID": true, "Revisions": true, "AgentUnread": true}},
		{reflect.TypeOf(domain.Notebook{}), reflect.TypeOf(notebookData{}), map[string]bool{"ID": true}},
		{reflect.TypeOf(domain.Template{}), reflect.TypeOf(templateData{}), map[string]bool{"ID": true}},
		{reflect.TypeOf(domain.Published{}), reflect.TypeOf(publishedData{}), nil},
		{reflect.TypeOf(domain.NoteOrigin{}), reflect.TypeOf(originData{}), nil},
	}
	for _, test := range tests {
		for i := 0; i < test.domainType.NumField(); i++ {
			name := test.domainType.Field(i).Name
			if _, ok := test.codecType.FieldByName(name); !ok && !test.excluded[name] {
				t.Errorf("%s.%s is not covered", test.domainType.Name(), name)
			}
		}
	}
}

func FuzzDecode(f *testing.F) {
	f.Add([]byte(`{"format":1,"kind":"note","id":"n","data":{}}`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		_, _ = DecodeNote(raw, "n")
		_, _ = DecodeNotebook(raw, "n")
		_, _ = DecodeTemplate(raw, "n")
	})
}
