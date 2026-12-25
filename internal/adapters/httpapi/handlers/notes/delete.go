package notes

import (
	"net/http"

	"dotnote/internal/adapters/httpapi/respond"
	"dotnote/internal/usecases/library"
)

func Delete(usecase library.TrashNoteUsecase, changed func()) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		output, err := usecase.Execute(r.Context(), library.TrashNoteInput{NoteID: r.PathValue("id")})
		if err != nil {
			respond.Error(w, r, err)
			return
		}
		changed()
		respond.JSON(w, http.StatusOK, output.Data)
	}
}
