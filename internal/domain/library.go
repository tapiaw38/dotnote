package domain

import "slices"

type DayActivity struct {
	Created int
	Edited  int
}

type Library struct {
	Notebooks   []Notebook
	Notes       []Note
	Templates   []Template
	Activity    map[string]DayActivity
	ActivityDay string
	ActivityIDs []string
}

func (l *Library) Clone() *Library {
	if l == nil {
		return nil
	}
	var notebooks []Notebook
	if l.Notebooks != nil {
		notebooks = make([]Notebook, len(l.Notebooks))
		for i, book := range l.Notebooks {
			notebooks[i] = book.Clone()
		}
	}
	var notes []Note
	if l.Notes != nil {
		notes = make([]Note, len(l.Notes))
		for i, note := range l.Notes {
			notes[i] = note.Clone()
		}
	}
	var templates []Template
	if l.Templates != nil {
		templates = make([]Template, len(l.Templates))
		for i, tmpl := range l.Templates {
			templates[i] = tmpl.Clone()
		}
	}
	var activity map[string]DayActivity
	if l.Activity != nil {
		activity = make(map[string]DayActivity, len(l.Activity))
		for day, act := range l.Activity {
			activity[day] = act
		}
	}
	return &Library{
		Notebooks:   notebooks,
		Notes:       notes,
		Templates:   templates,
		Activity:    activity,
		ActivityDay: l.ActivityDay,
		ActivityIDs: slices.Clone(l.ActivityIDs),
	}
}

func (l *Library) NoteByID(id string) *Note {
	index := slices.IndexFunc(l.Notes, func(n Note) bool { return n.ID == id })
	if index < 0 {
		return nil
	}
	return &l.Notes[index]
}

func (l *Library) NotebookByID(id string) *Notebook {
	index := slices.IndexFunc(l.Notebooks, func(b Notebook) bool { return b.ID == id })
	if index < 0 {
		return nil
	}
	return &l.Notebooks[index]
}

func (l *Library) HasNotebook(id string) bool { return l.NotebookByID(id) != nil }

const (
	SyncKindNote     = "note"
	SyncKindNotebook = "notebook"
	SyncKindTemplate = "template"
)

type SyncState struct {
	Enabled   bool
	UserID    string
	LibraryID string
	Cursor    int64
}

type SyncBase struct {
	Kind     string
	ID       string
	Revision int64
	BaseJSON string
}

type SyncKey struct {
	Kind string
	ID   string
}

type SyncPending struct {
	Kind     string
	ID       string
	Stamp    int64
	Revision int64
	BaseJSON string
	Note     *Note
	Notebook *Notebook
	Template *Template
}

type SyncApply func(*Library, []SyncBase) (*Library, []SyncBase, int64, []SyncKey, error)

func (l *Library) NotebookSubtree(id string) map[string]bool {
	subtree := map[string]bool{id: true}
	for changed := true; changed; {
		changed = false
		for _, book := range l.Notebooks {
			if book.ParentID != nil && subtree[*book.ParentID] && !subtree[book.ID] {
				subtree[book.ID] = true
				changed = true
			}
		}
	}
	return subtree
}
