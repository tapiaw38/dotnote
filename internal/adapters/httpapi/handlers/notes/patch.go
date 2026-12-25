package notes

import (
	"encoding/json"
	"net/http"

	"dotnote/internal/adapters/httpapi/respond"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/library"
)

type PatchRequest map[string]json.RawMessage

func (r PatchRequest) decode(field string, target any) (bool, apperrors.ApplicationError) {
	raw, present := r[field]
	if !present {
		return false, nil
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return false, apperrors.NewApplicationError(mappings.RequestInvalidError, err).AddExtraFields(map[string]any{"field": field})
	}
	return true, nil
}

func (r PatchRequest) patch() (library.NotePatch, apperrors.ApplicationError) {
	var patch library.NotePatch
	if _, present := r["version"]; !present {
		return patch, apperrors.NewApplicationError(mappings.NoteVersionInvalidError, nil)
	}
	for field, target := range map[string]any{"version": &patch.Version, "title": &patch.Title, "body": &patch.Body, "status": &patch.Status} {
		if _, err := r.decode(field, target); err != nil {
			return patch, err
		}
	}
	tagsSet, err := r.decode("tags", &patch.Tags)
	if err != nil {
		return patch, err
	}
	moveSet, err := r.decode("notebookId", &patch.NotebookID)
	patch.TagsSet, patch.MoveSet = tagsSet, moveSet
	return patch, err
}

func Patch(usecase library.PatchNoteUsecase, changed func()) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request PatchRequest
		if err := respond.Decode(w, r, &request); err != nil {
			respond.Error(w, r, err)
			return
		}
		patch, err := request.patch()
		if err != nil {
			respond.Error(w, r, err)
			return
		}
		output, err := usecase.Execute(r.Context(), library.PatchNoteInput{NoteID: r.PathValue("id"), Patch: patch})
		if err != nil {
			respond.Error(w, r, err)
			return
		}
		changed()
		respond.JSON(w, http.StatusOK, output.Data)
	}
}
