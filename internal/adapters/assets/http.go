package assets

import (
	"net/http"
	"strings"

	"dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/usecases/foldersync/engine"
)

type LinkedImages interface {
	NoteImage(noteID, dest string, probe bool) (engine.Image, error)
	NoteImages(noteID string) func(dest string, probe bool) (engine.Image, error)
}

type MediaHandler struct {
	service attachments.Repository
	linked  LinkedImages
	aliases attachments.AliasLookup
}

func NewMediaHandler(service attachments.Repository, linked LinkedImages) *MediaHandler {
	return &MediaHandler{service: service, linked: linked}
}

func (h *MediaHandler) UseAliases(aliases attachments.AliasLookup) {
	h.aliases = aliases
}
func (h *MediaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}
	if r.URL.Path == "/linked-media" && h.linked != nil {
		h.serveLinked(w, r)
		return
	}
	const prefix = "/media/"
	if !strings.HasPrefix(r.URL.Path, prefix) {
		http.NotFound(w, r)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, prefix)
	if id == "" || strings.Contains(id, "/") || strings.Contains(id, "\\") {
		http.NotFound(w, r)
		return
	}
	real, aliased, err := attachments.ResolveCited(h.service, h.aliases, id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	data, mime, err := h.service.ReadMedia(real)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	cache := "private, max-age=31536000, immutable"
	if aliased {
		cache = "no-store"
	}
	w.Header().Set("Cache-Control", cache)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (h *MediaHandler) serveLinked(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	image, err := h.linked.NoteImage(query.Get("note"), query.Get("src"), false)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", image.Type)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(image.Data)
}
