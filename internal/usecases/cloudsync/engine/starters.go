package engine

import (
	"slices"

	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/domain"
)

func removeStarters(lib *domain.Library, items []opened, starterNotes, starterBooks []string) {
	live := false
	remote := map[string]bool{}
	for _, item := range items {
		if item.ignore || item.change.Deleted {
			continue
		}
		live = true
		remote[item.kind+"\x00"+item.id] = true
	}
	if !live {
		return
	}
	proto := templates.StarterLibrary()
	keptNotes := lib.Notes[:0]
	for _, note := range lib.Notes {
		if slices.Contains(starterNotes, note.ID) && !remote[domain.SyncKindNote+"\x00"+note.ID] && starterNoteUntouched(note, lib, proto, starterBooks) {
			continue
		}
		keptNotes = append(keptNotes, note)
	}
	lib.Notes = keptNotes
	keptBooks := lib.Notebooks[:0]
	for _, book := range lib.Notebooks {
		if slices.Contains(starterBooks, book.ID) && !remote[domain.SyncKindNotebook+"\x00"+book.ID] && starterBookRemovable(book, lib, proto, starterNotes, starterBooks, remote) {
			continue
		}
		keptBooks = append(keptBooks, book)
	}
	lib.Notebooks = keptBooks
}

func starterNoteUntouched(note domain.Note, lib *domain.Library, proto *domain.Library, starterBooks []string) bool {
	sample := starterNoteByTitle(proto, note.Title)
	if sample == nil || note.Body != sample.Body || note.Status != sample.Status || !slices.Equal(note.Tags, sample.Tags) {
		return false
	}
	if note.DeletedAt != nil || note.Pinned != nil || note.ConflictCopy || note.Published != nil || note.Origin != nil {
		return false
	}
	if note.NotebookID == nil || !slices.Contains(starterBooks, *note.NotebookID) {
		return false
	}
	book := lib.NotebookByID(*note.NotebookID)
	sampleBook := proto.NotebookByID(*sample.NotebookID)
	return book != nil && sampleBook != nil && book.Name == sampleBook.Name
}

func starterNoteByTitle(proto *domain.Library, title string) *domain.Note {
	for i := range proto.Notes {
		if proto.Notes[i].Title == title {
			return &proto.Notes[i]
		}
	}
	return nil
}

func starterBookUntouched(book domain.Notebook, lib *domain.Library, proto *domain.Library, starterBooks []string) bool {
	if book.Icon != nil || book.Order != nil {
		return false
	}
	sample := starterBookByName(proto, book.Name)
	if sample == nil {
		return false
	}
	if sample.ParentID == nil {
		return book.ParentID == nil
	}
	if book.ParentID == nil {
		return false
	}
	parent := lib.NotebookByID(*book.ParentID)
	sampleParent := proto.NotebookByID(*sample.ParentID)
	return parent != nil && sampleParent != nil && parent.Name == sampleParent.Name && slices.Contains(starterBooks, parent.ID)
}

func starterBookByName(proto *domain.Library, name string) *domain.Notebook {
	for i := range proto.Notebooks {
		if proto.Notebooks[i].Name == name {
			return &proto.Notebooks[i]
		}
	}
	return nil
}

func starterBookRemovable(book domain.Notebook, lib *domain.Library, proto *domain.Library, starterNotes, starterBooks []string, remote map[string]bool) bool {
	if !starterBookUntouched(book, lib, proto, starterBooks) {
		return false
	}
	for _, note := range lib.Notes {
		if note.NotebookID != nil && *note.NotebookID == book.ID {
			return false
		}
	}
	for _, child := range lib.Notebooks {
		if child.ID == book.ID || child.ParentID == nil || *child.ParentID != book.ID {
			continue
		}
		if remote[domain.SyncKindNotebook+"\x00"+child.ID] || !slices.Contains(starterBooks, child.ID) || !starterBookUntouched(child, lib, proto, starterBooks) {
			return false
		}
		for _, note := range lib.Notes {
			if note.NotebookID != nil && *note.NotebookID == child.ID {
				return false
			}
		}
	}
	return true
}
