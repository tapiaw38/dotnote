package notebooks

import (
	"net/http"

	"dotnote/internal/adapters/httpapi/respond"
	"dotnote/internal/usecases/library"
)

type ListResponse struct {
	Notebooks []library.NotebookOutputData `json:"notebooks"`
}

func List(usecase library.ListNotebooksUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		output, err := usecase.Execute(r.Context(), library.ListNotebooksInput{})
		if err != nil {
			respond.Error(w, r, err)
			return
		}
		respond.JSON(w, http.StatusOK, ListResponse{Notebooks: output.Data})
	}
}
