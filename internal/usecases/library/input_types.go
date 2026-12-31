package library

import "dotnote/internal/domain"

type (
	NoteFields struct {
		ID               string
		NotebookID       *string
		Title            string
		Body             string
		Tags             []string
		Status           string
		UpdatedAt        float64
		Pinned           *bool
		SourceTemplateID *string
		CreatedAt        *float64
		DeletedAt        *float64
		AgentUnread      *bool
		Published        *PublishedFields
		Order            *float64
		Revisions        []RevisionFields
		ConflictCopy     bool
		Origin           *NoteOriginFields
	}

	NoteOriginFields struct {
		Client  string
		Project string
		Branch  string
		Commit  string
		At      int64
	}

	NotebookFields struct {
		ID       string
		Name     string
		ParentID *string
		Icon     *string
		Order    *float64
	}

	TemplateFields struct {
		ID                string
		Title             string
		Body              string
		Category          string
		Status            string
		Meta              map[string]any
		AgentInstructions string
	}

	RevisionFields struct {
		Title     string
		Body      string
		UpdatedAt float64
		SavedAt   float64
	}

	PublishedFields struct {
		GistID    string
		URL       string
		UpdatedAt float64
	}
)

func (f *PublishedFields) toDomain() *domain.Published {
	if f == nil {
		return nil
	}
	published := domain.Published(*f)
	return &published
}

func (f *NoteOriginFields) toDomain() *domain.NoteOrigin {
	if f == nil {
		return nil
	}
	origin := domain.NoteOrigin(*f)
	return &origin
}

func (f NoteFields) toDomain() domain.Note {
	var revisions []domain.Revision
	if f.Revisions != nil {
		revisions = make([]domain.Revision, 0, len(f.Revisions))
		for _, revision := range f.Revisions {
			revisions = append(revisions, domain.Revision(revision))
		}
	}
	return domain.Note{
		ID:               f.ID,
		NotebookID:       f.NotebookID,
		Title:            f.Title,
		Body:             f.Body,
		Tags:             append([]string{}, f.Tags...),
		Status:           domain.NoteStatus(f.Status),
		UpdatedAt:        f.UpdatedAt,
		Pinned:           f.Pinned,
		SourceTemplateID: f.SourceTemplateID,
		CreatedAt:        f.CreatedAt,
		DeletedAt:        f.DeletedAt,
		AgentUnread:      f.AgentUnread,
		Published:        f.Published.toDomain(),
		Order:            f.Order,
		Revisions:        revisions,
		ConflictCopy:     f.ConflictCopy,
		Origin:           f.Origin.toDomain(),
	}
}

func (f NotebookFields) toDomain() domain.Notebook { return domain.Notebook(f) }

func (f TemplateFields) toDomain() domain.Template { return domain.Template(f) }
