package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/thelonelyghost/job-assassin/internal/config"
	"github.com/thelonelyghost/job-assassin/internal/domain"
	"github.com/thelonelyghost/job-assassin/internal/llm"
	"github.com/thelonelyghost/job-assassin/internal/store"
)

type aiHandler struct {
	store     store.Storer
	aiConfig  *config.AIConfig
	llmClient *llm.Client
}

func (h *aiHandler) checkAI(w http.ResponseWriter) bool {
	if h.aiConfig == nil {
		writeError(w, http.StatusServiceUnavailable, "AI is not configured; add an ai {} block to server.hcl")
		return false
	}
	return true
}

func (h *aiHandler) analyze(w http.ResponseWriter, r *http.Request) {
	if !h.checkAI(w) {
		return
	}
	id := r.PathValue("id")
	app, err := h.store.GetApplication(id)
	if errors.Is(err, domain.ErrNotFound) {
		writeError(w, http.StatusNotFound, "application not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.aiConfig.Timeout+5*time.Second)
	defer cancel()

	analysis, err := llm.Hitman(ctx, h.llmClient, h.aiConfig.HitmanModel, app, h.aiConfig.SupportsTools, llm.FetchAsMarkdown)
	if err != nil {
		if isTimeout(ctx) || isDeadlineError(err) {
			writeError(w, http.StatusGatewayTimeout, "AI request timed out")
			return
		}
		writeError(w, http.StatusBadGateway, "AI error: "+err.Error())
		return
	}

	app.JDAnalysis = analysis
	app.UpdatedAt = time.Now().UTC()
	if err := h.store.UpdateApplication(app); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, analysis)
}

func (h *aiHandler) draft(w http.ResponseWriter, r *http.Request) {
	if !h.checkAI(w) {
		return
	}
	id := r.PathValue("id")
	app, err := h.store.GetApplication(id)
	if errors.Is(err, domain.ErrNotFound) {
		writeError(w, http.StatusNotFound, "application not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if app.JDAnalysis == nil {
		writeError(w, http.StatusUnprocessableEntity, "job description has not been analyzed; run Hitman first")
		return
	}

	masterResume, err := h.store.GetMasterResume()
	if errors.Is(err, domain.ErrNotFound) {
		writeError(w, http.StatusUnprocessableEntity, "no master resume found; save a master resume before running Ghostwriter")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.aiConfig.Timeout+5*time.Second)
	defer cancel()

	resume, err := llm.Ghostwriter(ctx, h.llmClient, h.aiConfig.GhostwriterModel, app, masterResume)
	if err != nil {
		if isTimeout(ctx) || isDeadlineError(err) {
			writeError(w, http.StatusGatewayTimeout, "AI request timed out")
			return
		}
		writeError(w, http.StatusBadGateway, "AI error: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"resume": resume})
}

func (h *aiHandler) score(w http.ResponseWriter, r *http.Request) {
	if !h.checkAI(w) {
		return
	}
	id := r.PathValue("id")
	app, err := h.store.GetApplication(id)
	if errors.Is(err, domain.ErrNotFound) {
		writeError(w, http.StatusNotFound, "application not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if app.JDAnalysis == nil {
		writeError(w, http.StatusUnprocessableEntity, "job description has not been analyzed; run Hitman first")
		return
	}

	var body struct {
		Resume *domain.JSONResume `json:"resume"`
	}
	if err := decodeJSON(r, &body); err != nil || body.Resume == nil {
		writeError(w, http.StatusBadRequest, "resume is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.aiConfig.Timeout+5*time.Second)
	defer cancel()

	scoreResult, err := llm.Handler(ctx, h.llmClient, h.aiConfig.HandlerModel, app, body.Resume)
	if err != nil {
		if isTimeout(ctx) || isDeadlineError(err) {
			writeError(w, http.StatusGatewayTimeout, "AI request timed out")
			return
		}
		writeError(w, http.StatusBadGateway, "AI error: "+err.Error())
		return
	}

	app.ResumeScore = scoreResult
	app.UpdatedAt = time.Now().UTC()
	if err := h.store.UpdateApplication(app); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, scoreResult)
}

func isTimeout(ctx context.Context) bool {
	return errors.Is(ctx.Err(), context.DeadlineExceeded)
}

func isDeadlineError(err error) bool {
	return errors.Is(err, context.DeadlineExceeded)
}
