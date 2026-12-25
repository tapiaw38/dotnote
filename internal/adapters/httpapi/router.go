package httpapi

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"dotnote/internal/adapters/httpapi/handlers/notebooks"
	"dotnote/internal/adapters/httpapi/handlers/notes"
	"dotnote/internal/adapters/httpapi/handlers/tags"
	"dotnote/internal/adapters/httpapi/respond"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/library"
)

type methods map[string]http.HandlerFunc

func (m methods) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if handler, ok := m[r.Method]; ok {
		handler(w, r)
		return
	}
	respond.MethodNotAllowed(w, r)
}

func NewRouter(server *Server, usecases library.Usecases) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/notes", methods{
		http.MethodGet:  notes.List(usecases.SearchNotes),
		http.MethodPost: notes.Create(usecases.CreateExternalNote, server.Changed),
	})
	mux.Handle("/notes/{id}", methods{
		http.MethodGet:    notes.Get(usecases.GetNote),
		http.MethodPatch:  notes.Patch(usecases.PatchNote, server.Changed),
		http.MethodDelete: notes.Delete(usecases.TrashNote, server.Changed),
	})
	mux.Handle("/notebooks", methods{http.MethodGet: notebooks.List(usecases.ListNotebooks)})
	mux.Handle("/tags", methods{http.MethodGet: tags.List(usecases.ListTags)})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		respond.Error(w, r, apperrors.NewApplicationError(mappings.APIRouteNotFoundError, nil))
	})
	return authorize(server, mux)
}

func authorize(server *Server, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		expected := server.Token()
		if expected == "" || token == "" || subtle.ConstantTimeCompare([]byte(token), []byte(expected)) != 1 {
			respond.Error(w, r, apperrors.NewApplicationError(mappings.APIAuthUnauthorizedError, nil))
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && server.ReadOnly() {
			respond.Error(w, r, apperrors.NewApplicationError(mappings.APIWriteForbiddenError, nil))
			return
		}
		next.ServeHTTP(w, r)
	})
}
