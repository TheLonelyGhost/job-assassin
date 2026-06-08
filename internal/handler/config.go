package handler

import (
	"net/http"

	"github.com/thelonelyghost/job-assassin/internal/config"
)

type configHandler struct {
	aiConfig *config.AIConfig
}

func (h *configHandler) serve(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{
		"ai_enabled": h.aiConfig != nil,
	})
}
