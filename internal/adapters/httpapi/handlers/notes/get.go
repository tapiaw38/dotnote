package notes

import (
	"net/http"

	"dotnote/internal/adapters/httpapi/respond"
	"dotnote/internal/usecases/library"
)

func Get(usecase library.GetNoteUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		output, err := usecase.Execute(r.Context(), library.GetNoteInput{NoteID: r.PathValue("id")})
		if err != nil {
			respond.Error(w, r, err)
			return
		}
		respond.JSON(w, http.StatusOK, output.Data)
	}
}
