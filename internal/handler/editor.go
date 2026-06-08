package handler

import (
	"errors"
	"io/fs"
	"net/http"

	"github.com/thelonelyghost/job-assassin/internal/domain"
	"github.com/thelonelyghost/job-assassin/internal/store"
	"github.com/thelonelyghost/job-assassin/web"
)

type editorHandler struct {
	store store.Storer
}

func (h *editorHandler) serve(w http.ResponseWriter, r *http.Request) {
	content, err := fs.ReadFile(web.StaticFS, "editor.html")
	if err != nil {
		http.Error(w, "editor not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(content)
}

func (h *editorHandler) serveApplication(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	_, err := h.store.GetApplication(id)
	if errors.Is(err, domain.ErrNotFound) {
		writeError(w, http.StatusNotFound, "application not found")
		return
	}
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	content, err := fs.ReadFile(web.StaticFS, "application-editor.html")
	if err != nil {
		http.Error(w, "application editor not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(content)
}
