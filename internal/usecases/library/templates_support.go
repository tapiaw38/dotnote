package library

import (
	"slices"

	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
)

func templateCatalog(app *appcontext.Context) templates.Repository {
	if app != nil && app.Repositories != nil && app.Repositories.Templates != nil {
		return app.Repositories.Templates
	}
	return templates.NewRepository()
}

func noteTemplates(app *appcontext.Context) []domain.Template {
	return templateCatalog(app).NoteTemplates()
}

func notebookTemplates(app *appcontext.Context) []domain.NotebookTemplate {
	return templateCatalog(app).NotebookTemplates()
}

func templateByID(app *appcontext.Context, lib *domain.Library, id string) (domain.Template, bool) {
	all := append(noteTemplates(app), lib.Templates...)
	index := slices.IndexFunc(all, func(template domain.Template) bool { return template.ID == id })
	if index < 0 {
		return domain.Template{}, false
	}
	return all[index], true
}

func notebookTemplateByID(app *appcontext.Context, id string) (domain.NotebookTemplate, bool) {
	items := notebookTemplates(app)
	index := slices.IndexFunc(items, func(template domain.NotebookTemplate) bool { return template.ID == id })
	if index < 0 {
		return domain.NotebookTemplate{}, false
	}
	return items[index], true
}
