package tags

import (
	"net/http"

	"dotnote/internal/adapters/httpapi/respond"
	"dotnote/internal/usecases/library"
)

type ListResponse struct {
	Tags []string `json:"tags"`
}

func List(usecase library.ListTagsUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		output, err := usecase.Execute(r.Context(), library.ListTagsInput{})
		if err != nil {
			respond.Error(w, r, err)
			return
		}
		respond.JSON(w, http.StatusOK, ListResponse{Tags: output.Data})
	}
}
