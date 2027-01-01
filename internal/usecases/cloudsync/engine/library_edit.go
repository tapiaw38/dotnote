package engine

import "dotnote/internal/domain"

func templateByID(lib *domain.Library, id string) *domain.Template {
	for i := range lib.Templates {
		if lib.Templates[i].ID == id {
			cloned := lib.Templates[i].Clone()
			return &cloned
		}
	}
	return nil
}

func replaceNote(lib *domain.Library, id string, note *domain.Note) {
	for i := range lib.Notes {
		if lib.Notes[i].ID == id {
			if note == nil {
				lib.Notes = append(lib.Notes[:i], lib.Notes[i+1:]...)
				return
			}
			lib.Notes[i] = note.Clone()
			return
		}
	}
	if note != nil {
		lib.Notes = append(lib.Notes, note.Clone())
	}
}

func replaceBook(lib *domain.Library, id string, book *domain.Notebook) {
	for i := range lib.Notebooks {
		if lib.Notebooks[i].ID == id {
			if book == nil {
				lib.Notebooks = append(lib.Notebooks[:i], lib.Notebooks[i+1:]...)
				return
			}
			lib.Notebooks[i] = book.Clone()
			return
		}
	}
	if book != nil {
		lib.Notebooks = append(lib.Notebooks, book.Clone())
	}
}

func replaceTemplate(lib *domain.Library, id string, tmpl *domain.Template) {
	for i := range lib.Templates {
		if lib.Templates[i].ID == id {
			if tmpl == nil {
				lib.Templates = append(lib.Templates[:i], lib.Templates[i+1:]...)
				return
			}
			lib.Templates[i] = tmpl.Clone()
			return
		}
	}
	if tmpl != nil {
		lib.Templates = append(lib.Templates, tmpl.Clone())
	}
}
