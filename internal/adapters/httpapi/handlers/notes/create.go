package notes

import (
	"net/http"

	"dotnote/internal/adapters/httpapi/respond"
	"dotnote/internal/usecases/library"
)

type CreateRequest struct {
	ID         string   `json:"id"`
	NotebookID *string  `json:"notebookId"`
	Title      string   `json:"title"`
	Body       string   `json:"body"`
	Tags       []string `json:"tags"`
	Status     string   `json:"status"`
	UpdatedAt  float64  `json:"updatedAt"`
}

func Create(usecase library.CreateExternalNoteUsecase, changed func()) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request CreateRequest
		if err := respond.Decode(w, r, &request); err != nil {
			respond.Error(w, r, err)
			return
		}
		output, err := usecase.Execute(r.Context(), library.CreateExternalNoteInput(request))
		if err != nil {
			respond.Error(w, r, err)
			return
		}
		changed()
		respond.JSON(w, http.StatusCreated, output.Data)
	}
}
