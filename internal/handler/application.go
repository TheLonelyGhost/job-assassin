package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/thelonelyghost/job-assassin/internal/domain"
	"github.com/thelonelyghost/job-assassin/internal/store"
)

type applicationHandler struct {
	store store.Storer
}

type createRequest struct {
	JDURL string `json:"jd_url"`
}

type updateRequest struct {
	JDURL  *string            `json:"jd_url,omitempty"`
	Resume *domain.JSONResume `json:"resume,omitempty"`
}

func (h *applicationHandler) list(w http.ResponseWriter, r *http.Request) {
	apps, err := h.store.ListApplications()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, apps)
}

func (h *applicationHandler) create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := decodeJSON(r, &req); err != nil || req.JDURL == "" {
		writeError(w, http.StatusBadRequest, "jd_url is required")
		return
	}
	now := time.Now().UTC()
	a := &domain.Application{
		JDURL:     req.JDURL,
		CreatedAt: now,
		UpdatedAt: now,
	}
	spotted := now
	a.Phases.SpottedAt = &spotted
	if err := h.store.CreateApplication(a); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func (h *applicationHandler) get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := h.store.GetApplication(id)
	if errors.Is(err, domain.ErrNotFound) {
		writeError(w, http.StatusNotFound, "application not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *applicationHandler) update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := h.store.GetApplication(id)
	if errors.Is(err, domain.ErrNotFound) {
		writeError(w, http.StatusNotFound, "application not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	var req updateRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.JDURL != nil {
		a.JDURL = *req.JDURL
	}
	if req.Resume != nil {
		a.Resume = req.Resume
	}
	a.UpdatedAt = time.Now().UTC()
	if err := h.store.UpdateApplication(a); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *applicationHandler) delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := h.store.DeleteApplication(id)
	if errors.Is(err, domain.ErrNotFound) {
		writeError(w, http.StatusNotFound, "application not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *applicationHandler) advance(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := h.store.GetApplication(id)
	if errors.Is(err, domain.ErrNotFound) {
		writeError(w, http.StatusNotFound, "application not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := a.Advance(); errors.Is(err, domain.ErrInvalidTransition) {
		writeError(w, http.StatusConflict, "invalid phase transition")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := h.store.UpdateApplication(a); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *applicationHandler) accept(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := h.store.GetApplication(id)
	if errors.Is(err, domain.ErrNotFound) {
		writeError(w, http.StatusNotFound, "application not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := a.Accept(); errors.Is(err, domain.ErrInvalidTransition) {
		writeError(w, http.StatusConflict, "invalid phase transition")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := h.store.UpdateApplication(a); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *applicationHandler) reject(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := h.store.GetApplication(id)
	if errors.Is(err, domain.ErrNotFound) {
		writeError(w, http.StatusNotFound, "application not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := a.Reject(); errors.Is(err, domain.ErrInvalidTransition) {
		writeError(w, http.StatusConflict, "invalid phase transition")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := h.store.UpdateApplication(a); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, a)
}
