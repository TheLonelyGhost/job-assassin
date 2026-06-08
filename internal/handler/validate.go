package handler

import (
	"io"
	"net/http"

	"github.com/thelonelyghost/job-assassin/internal/schema"
)

type validateHandler struct{}

type validationResponse struct {
	Valid  bool                     `json:"valid"`
	Errors []schema.ValidationError `json:"errors,omitempty"`
}

func (h *validateHandler) validate(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, validationResponse{
			Valid:  false,
			Errors: []schema.ValidationError{{Location: "", Message: "invalid JSON"}},
		})
		return
	}

	valid, errs, err := schema.Validate(body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, validationResponse{
			Valid:  false,
			Errors: []schema.ValidationError{{Location: "", Message: "invalid JSON"}},
		})
		return
	}

	if !valid {
		writeJSON(w, http.StatusUnprocessableEntity, validationResponse{
			Valid:  false,
			Errors: errs,
		})
		return
	}

	writeJSON(w, http.StatusOK, validationResponse{Valid: true})
}
