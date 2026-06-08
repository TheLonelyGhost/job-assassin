package handler

import (
	"errors"
	"net/http"

	"github.com/thelonelyghost/job-assassin/internal/domain"
	"github.com/thelonelyghost/job-assassin/internal/store"
)

type resumeHandler struct {
	store store.Storer
}

func (h *resumeHandler) get(w http.ResponseWriter, r *http.Request) {
	resume, err := h.store.GetMasterResume()
	if errors.Is(err, domain.ErrNotFound) {
		writeError(w, http.StatusNotFound, "no master resume found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resume)
}

func (h *resumeHandler) put(w http.ResponseWriter, r *http.Request) {
	var resume domain.MasterResume
	if err := decodeJSON(r, &resume); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if err := h.store.PutMasterResume(&resume); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resume)
}
