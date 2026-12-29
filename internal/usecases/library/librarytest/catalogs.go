package librarytest

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/usecases/library"
)

func (s *Service) AddNotebook(book domain.Notebook) error {
	_, err := s.Usecases.AddNotebook.Execute(context.Background(), library.AddNotebookInput{Notebook: library.NotebookFields(book)})
	return failure(err)
}

func (s *Service) RenameNotebook(id, name string) error {
	_, err := s.Usecases.RenameNotebook.Execute(context.Background(), library.RenameNotebookInput{NotebookID: id, Name: name})
	return failure(err)
}

func (s *Service) MoveNotebook(id string, parentID *string) error {
	_, err := s.Usecases.MoveNotebook.Execute(context.Background(), library.MoveNotebookInput{NotebookID: id, ParentID: parentID})
	return failure(err)
}

func (s *Service) SetNotebookIcon(id string, icon *string) error {
	_, err := s.Usecases.SetNotebookIcon.Execute(context.Background(), library.SetNotebookIconInput{NotebookID: id, Icon: icon})
	return failure(err)
}

func (s *Service) DeleteNotebook(id string) error {
	_, err := s.Usecases.DeleteNotebook.Execute(context.Background(), library.DeleteNotebookInput{NotebookID: id})
	return failure(err)
}

func (s *Service) ReorderNotebook(id string, parentID, beforeID, afterID *string) (float64, error) {
	output, err := s.Usecases.ReorderNotebook.Execute(context.Background(), library.ReorderNotebookInput{NotebookID: id, ParentID: parentID, BeforeID: beforeID, AfterID: afterID})
	if err != nil {
		return 0, err
	}
	return output.Data, nil
}

func (s *Service) CreateNotebookFromTemplate(templateID string) (*domain.Notebook, error) {
	output, err := s.Usecases.CreateNotebookFromTemplate.Execute(context.Background(), library.CreateNotebookFromTemplateInput{TemplateID: templateID})
	if err != nil {
		return nil, err
	}
	book := domain.Notebook(output.Data)
	return &book, nil
}

func (s *Service) SaveTemplate(template domain.Template) error {
	_, err := s.Usecases.SaveTemplate.Execute(context.Background(), library.SaveTemplateInput{Template: library.TemplateFields(template)})
	return failure(err)
}

func (s *Service) DeleteTemplate(id string) error {
	_, err := s.Usecases.DeleteTemplate.Execute(context.Background(), library.DeleteTemplateInput{TemplateID: id})
	return failure(err)
}

func (s *Service) ListTemplates() ([]domain.Template, error) {
	output, err := s.Usecases.ListTemplates.Execute(context.Background(), library.ListTemplatesInput{})
	if err != nil {
		return nil, err
	}
	return decodeTemplates(output.Data), nil
}
