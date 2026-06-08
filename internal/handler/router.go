package handler

import (
	"net/http"

	"github.com/thelonelyghost/job-assassin/internal/config"
	"github.com/thelonelyghost/job-assassin/internal/llm"
	"github.com/thelonelyghost/job-assassin/internal/store"
	"github.com/thelonelyghost/job-assassin/web"
)

// NewRouter creates the HTTP handler mux with all application routes.
func NewRouter(s store.Storer, aiCfg *config.AIConfig) *http.ServeMux {
	mux := http.NewServeMux()

	rh := &resumeHandler{store: s}
	mux.HandleFunc("GET /resume", rh.get)
	mux.HandleFunc("PUT /resume", rh.put)

	ah := &applicationHandler{store: s}
	mux.HandleFunc("GET /applications", ah.list)
	mux.HandleFunc("POST /applications", ah.create)
	mux.HandleFunc("GET /applications/{id}", ah.get)
	mux.HandleFunc("PUT /applications/{id}", ah.update)
	mux.HandleFunc("DELETE /applications/{id}", ah.delete)
	mux.HandleFunc("POST /applications/{id}/advance", ah.advance)
	mux.HandleFunc("POST /applications/{id}/accept", ah.accept)
	mux.HandleFunc("POST /applications/{id}/reject", ah.reject)

	vh := &validateHandler{}
	mux.HandleFunc("POST /resume/validate", vh.validate)

	eh := &editorHandler{store: s}
	mux.HandleFunc("GET /editor", eh.serve)
	mux.HandleFunc("GET /applications/{id}/editor", eh.serveApplication)

	oh := &openapiHandler{}
	mux.HandleFunc("GET /openapi.json", oh.serveJSON)
	mux.HandleFunc("GET /openapi.yaml", oh.serveYAML)
	mux.HandleFunc("GET /openapi.yml", oh.serveYAML)

	cfgh := &configHandler{aiConfig: aiCfg}
	mux.HandleFunc("GET /config", cfgh.serve)

	var llmClient *llm.Client
	if aiCfg != nil {
		llmClient = llm.NewClient(aiCfg.BaseURL, aiCfg.Model, aiCfg.Timeout)
	}
	aih := &aiHandler{store: s, aiConfig: aiCfg, llmClient: llmClient}
	mux.HandleFunc("POST /applications/{id}/analyze", aih.analyze)
	mux.HandleFunc("POST /applications/{id}/draft", aih.draft)
	mux.HandleFunc("POST /applications/{id}/score", aih.score)

	mux.Handle("/", http.FileServer(http.FS(web.StaticFS)))

	return mux
}
