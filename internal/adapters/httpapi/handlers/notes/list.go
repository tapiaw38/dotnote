package notes

import (
	"net/http"

	"dotnote/internal/adapters/httpapi/respond"
	"dotnote/internal/usecases/library"
)

type ListResponse struct {
	Notes []library.NoteOutputData `json:"notes"`
}

func List(usecase library.SearchNotesUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		output, err := usecase.Execute(r.Context(), library.SearchNotesInput{Search: r.URL.Query().Get("q"), Order: "updated-desc"})
		if err != nil {
			respond.Error(w, r, err)
			return
		}
		respond.JSON(w, http.StatusOK, ListResponse{Notes: output.Data})
	}
}
