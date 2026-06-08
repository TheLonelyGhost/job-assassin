package handler

import (
	"encoding/json"
	"net/http"
	"sync"
)

type oaInfo struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

type oaSchema struct {
	Ref        string               `json:"$ref,omitempty"`
	Type       string               `json:"type,omitempty"`
	Format     string               `json:"format,omitempty"`
	Properties map[string]*oaSchema `json:"properties,omitempty"`
	Items      *oaSchema            `json:"items,omitempty"`
	Required   []string             `json:"required,omitempty"`
	Nullable   bool                 `json:"nullable,omitempty"`
}

type oaMediaType struct {
	Schema *oaSchema `json:"schema,omitempty"`
}

type oaRequestBody struct {
	Required bool                    `json:"required"`
	Content  map[string]*oaMediaType `json:"content"`
}

type oaResponse struct {
	Description string                  `json:"description"`
	Content     map[string]*oaMediaType `json:"content,omitempty"`
}

type oaOperation struct {
	Summary     string                 `json:"summary"`
	OperationID string                 `json:"operationId"`
	RequestBody *oaRequestBody         `json:"requestBody,omitempty"`
	Responses   map[string]*oaResponse `json:"responses"`
}

type oaPathItem struct {
	Get    *oaOperation `json:"get,omitempty"`
	Post   *oaOperation `json:"post,omitempty"`
	Put    *oaOperation `json:"put,omitempty"`
	Delete *oaOperation `json:"delete,omitempty"`
}

type oaComponents struct {
	Schemas map[string]*oaSchema `json:"schemas"`
}

type oaDoc struct {
	OpenAPI    string                 `json:"openapi"`
	Info       oaInfo                 `json:"info"`
	Paths      map[string]*oaPathItem `json:"paths"`
	Components oaComponents           `json:"components"`
}

var ref = func(name string) *oaSchema { return &oaSchema{Ref: "#/components/schemas/" + name} }

var openAPIDocument = &oaDoc{
	OpenAPI: "3.1.0",
	Info: oaInfo{
		Title:   "Job Assassin",
		Version: "0.1.0",
	},
	Components: oaComponents{
		Schemas: map[string]*oaSchema{
			"Error": {
				Type: "object",
				Properties: map[string]*oaSchema{
					"error": {Type: "string"},
				},
				Required: []string{"error"},
			},
			"Phases": {
				Type: "object",
				Properties: map[string]*oaSchema{
					"spotted_at":   {Type: "string", Format: "date-time", Nullable: true},
					"applied_at":   {Type: "string", Format: "date-time", Nullable: true},
					"screening_at": {Type: "string", Format: "date-time", Nullable: true},
					"interview_at": {Type: "string", Format: "date-time", Nullable: true},
					"offer_at":     {Type: "string", Format: "date-time", Nullable: true},
					"accepted_at":  {Type: "string", Format: "date-time", Nullable: true},
					"rejected_at":  {Type: "string", Format: "date-time", Nullable: true},
				},
			},
			"ValidationResult": {
				Type: "object",
				Properties: map[string]*oaSchema{
					"valid": {Type: "boolean"},
					"errors": {
						Type: "array",
						Items: &oaSchema{
							Type: "object",
							Properties: map[string]*oaSchema{
								"location": {Type: "string"},
								"message":  {Type: "string"},
							},
						},
					},
				},
				Required: []string{"valid"},
			},
			"JSONResume": {
				Type: "object",
				Properties: map[string]*oaSchema{
					"basics":       {Type: "object"},
					"work":         {Type: "array", Items: &oaSchema{Type: "object"}},
					"volunteer":    {Type: "array", Items: &oaSchema{Type: "object"}},
					"education":    {Type: "array", Items: &oaSchema{Type: "object"}},
					"awards":       {Type: "array", Items: &oaSchema{Type: "object"}},
					"certificates": {Type: "array", Items: &oaSchema{Type: "object"}},
					"publications": {Type: "array", Items: &oaSchema{Type: "object"}},
					"skills":       {Type: "array", Items: &oaSchema{Type: "object"}},
					"languages":    {Type: "array", Items: &oaSchema{Type: "object"}},
					"interests":    {Type: "array", Items: &oaSchema{Type: "object"}},
					"references":   {Type: "array", Items: &oaSchema{Type: "object"}},
					"projects":     {Type: "array", Items: &oaSchema{Type: "object"}},
					"meta":         {Type: "object"},
				},
			},
			"Application": {
				Type: "object",
				Properties: map[string]*oaSchema{
					"id":           {Type: "string"},
					"jd_url":       {Type: "string", Format: "uri"},
					"resume":       ref("JSONResume"),
					"phases":       ref("Phases"),
					"created_at":   {Type: "string", Format: "date-time"},
					"updated_at":   {Type: "string", Format: "date-time"},
					"jd_analysis":  ref("JDAnalysis"),
					"resume_score": ref("ResumeScore"),
				},
				Required: []string{"id", "jd_url", "phases", "created_at", "updated_at"},
			},
			"JDAnalysis": {
				Type: "object",
				Properties: map[string]*oaSchema{
					"required_skills":  {Type: "array", Items: &oaSchema{Type: "string"}},
					"preferred_skills": {Type: "array", Items: &oaSchema{Type: "string"}},
					"qualifications":   {Type: "array", Items: &oaSchema{Type: "string"}},
					"keywords":         {Type: "array", Items: &oaSchema{Type: "string"}},
					"company_name":     {Type: "string"},
					"role_name":        {Type: "string"},
					"raw_markdown":     {Type: "string"},
					"analyzed_at":      {Type: "string", Format: "date-time"},
				},
				Required: []string{"analyzed_at"},
			},
			"ResumeScore": {
				Type: "object",
				Properties: map[string]*oaSchema{
					"score":      {Type: "integer"},
					"likelihood": {Type: "string"},
					"strengths":  {Type: "array", Items: &oaSchema{Type: "string"}},
					"gaps":       {Type: "array", Items: &oaSchema{Type: "string"}},
					"scored_at":  {Type: "string", Format: "date-time"},
				},
				Required: []string{"score", "likelihood", "scored_at"},
			},
			"Config": {
				Type: "object",
				Properties: map[string]*oaSchema{
					"ai_enabled": {Type: "boolean"},
				},
				Required: []string{"ai_enabled"},
			},
		},
	},
	Paths: map[string]*oaPathItem{
		"/resume/validate": {
			Post: &oaOperation{
				Summary:     "Validate a JSON Resume document",
				OperationID: "validateResume",
				RequestBody: &oaRequestBody{
					Required: true,
					Content:  jsonContent(ref("JSONResume")),
				},
				Responses: map[string]*oaResponse{
					"200": {
						Description: "Document is valid",
						Content:     jsonContent(ref("ValidationResult")),
					},
					"422": {
						Description: "Document fails schema validation",
						Content:     jsonContent(ref("ValidationResult")),
					},
					"400": {
						Description: "Malformed JSON",
						Content:     jsonContent(ref("ValidationResult")),
					},
				},
			},
		},
		"/resume": {
			Get: &oaOperation{
				Summary:     "Get master resume",
				OperationID: "getResume",
				Responses: map[string]*oaResponse{
					"200": {
						Description: "Master resume",
						Content:     jsonContent(ref("JSONResume")),
					},
					"404": {
						Description: "No master resume stored",
						Content:     jsonContent(ref("Error")),
					},
				},
			},
			Put: &oaOperation{
				Summary:     "Save master resume",
				OperationID: "putResume",
				RequestBody: &oaRequestBody{
					Required: true,
					Content:  jsonContent(ref("JSONResume")),
				},
				Responses: map[string]*oaResponse{
					"200": {
						Description: "Saved resume",
						Content:     jsonContent(ref("JSONResume")),
					},
					"400": {
						Description: "Invalid JSON",
						Content:     jsonContent(ref("Error")),
					},
				},
			},
		},
		"/applications": {
			Get: &oaOperation{
				Summary:     "List all applications",
				OperationID: "listApplications",
				Responses: map[string]*oaResponse{
					"200": {
						Description: "Array of applications",
						Content: jsonContent(&oaSchema{
							Type:  "array",
							Items: ref("Application"),
						}),
					},
				},
			},
			Post: &oaOperation{
				Summary:     "Create an application",
				OperationID: "createApplication",
				RequestBody: &oaRequestBody{
					Required: true,
					Content: jsonContent(&oaSchema{
						Type: "object",
						Properties: map[string]*oaSchema{
							"jd_url": {Type: "string", Format: "uri"},
						},
						Required: []string{"jd_url"},
					}),
				},
				Responses: map[string]*oaResponse{
					"201": {
						Description: "Created application",
						Content:     jsonContent(ref("Application")),
					},
					"400": {
						Description: "Missing or invalid jd_url",
						Content:     jsonContent(ref("Error")),
					},
				},
			},
		},
		"/applications/{id}": {
			Get: &oaOperation{
				Summary:     "Get an application",
				OperationID: "getApplication",
				Responses: map[string]*oaResponse{
					"200": {
						Description: "Application",
						Content:     jsonContent(ref("Application")),
					},
					"404": {
						Description: "Application not found",
						Content:     jsonContent(ref("Error")),
					},
				},
			},
			Put: &oaOperation{
				Summary:     "Update an application",
				OperationID: "updateApplication",
				RequestBody: &oaRequestBody{
					Required: true,
					Content: jsonContent(&oaSchema{
						Type: "object",
						Properties: map[string]*oaSchema{
							"jd_url": {Type: "string", Format: "uri"},
							"resume": ref("JSONResume"),
						},
					}),
				},
				Responses: map[string]*oaResponse{
					"200": {
						Description: "Updated application",
						Content:     jsonContent(ref("Application")),
					},
					"400": {
						Description: "Invalid JSON",
						Content:     jsonContent(ref("Error")),
					},
					"404": {
						Description: "Application not found",
						Content:     jsonContent(ref("Error")),
					},
				},
			},
			Delete: &oaOperation{
				Summary:     "Delete an application",
				OperationID: "deleteApplication",
				Responses: map[string]*oaResponse{
					"204": {Description: "Deleted"},
					"404": {
						Description: "Application not found",
						Content:     jsonContent(ref("Error")),
					},
				},
			},
		},
		"/applications/{id}/advance": {
			Post: &oaOperation{
				Summary:     "Advance application to next phase",
				OperationID: "advanceApplication",
				Responses: map[string]*oaResponse{
					"200": {
						Description: "Updated application",
						Content:     jsonContent(ref("Application")),
					},
					"404": {
						Description: "Application not found",
						Content:     jsonContent(ref("Error")),
					},
					"409": {
						Description: "Invalid phase transition",
						Content:     jsonContent(ref("Error")),
					},
				},
			},
		},
		"/applications/{id}/accept": {
			Post: &oaOperation{
				Summary:     "Accept an offer",
				OperationID: "acceptApplication",
				Responses: map[string]*oaResponse{
					"200": {
						Description: "Updated application",
						Content:     jsonContent(ref("Application")),
					},
					"404": {
						Description: "Application not found",
						Content:     jsonContent(ref("Error")),
					},
					"409": {
						Description: "Invalid phase transition",
						Content:     jsonContent(ref("Error")),
					},
				},
			},
		},
		"/applications/{id}/reject": {
			Post: &oaOperation{
				Summary:     "Reject an application",
				OperationID: "rejectApplication",
				Responses: map[string]*oaResponse{
					"200": {
						Description: "Updated application",
						Content:     jsonContent(ref("Application")),
					},
					"404": {
						Description: "Application not found",
						Content:     jsonContent(ref("Error")),
					},
					"409": {
						Description: "Invalid phase transition",
						Content:     jsonContent(ref("Error")),
					},
				},
			},
		},
		"/config": {
			Get: &oaOperation{
				Summary:     "Get server capabilities",
				OperationID: "getConfig",
				Responses: map[string]*oaResponse{
					"200": {
						Description: "Server capability flags",
						Content:     jsonContent(ref("Config")),
					},
				},
			},
		},
		"/applications/{id}/editor": {
			Get: &oaOperation{
				Summary:     "Serve application-scoped resume editor",
				OperationID: "getApplicationEditor",
				Responses: map[string]*oaResponse{
					"200": {
						Description: "Editor HTML page",
						Content:     map[string]*oaMediaType{"text/html": {}},
					},
					"404": {
						Description: "Application not found",
						Content:     jsonContent(ref("Error")),
					},
				},
			},
		},
		"/applications/{id}/analyze": {
			Post: &oaOperation{
				Summary:     "Analyze job description (Hitman)",
				OperationID: "analyzeApplication",
				Responses: map[string]*oaResponse{
					"200": {
						Description: "Job description analysis",
						Content:     jsonContent(ref("JDAnalysis")),
					},
					"404": {
						Description: "Application not found",
						Content:     jsonContent(ref("Error")),
					},
					"502": {
						Description: "AI backend error",
						Content:     jsonContent(ref("Error")),
					},
					"503": {
						Description: "AI not configured",
						Content:     jsonContent(ref("Error")),
					},
					"504": {
						Description: "AI request timed out",
						Content:     jsonContent(ref("Error")),
					},
				},
			},
		},
		"/applications/{id}/draft": {
			Post: &oaOperation{
				Summary:     "Draft tailored resume (Ghostwriter)",
				OperationID: "draftApplication",
				Responses: map[string]*oaResponse{
					"200": {
						Description: "Tailored resume draft",
						Content: jsonContent(&oaSchema{
							Type:       "object",
							Properties: map[string]*oaSchema{"resume": ref("JSONResume")},
							Required:   []string{"resume"},
						}),
					},
					"404": {
						Description: "Application not found",
						Content:     jsonContent(ref("Error")),
					},
					"422": {
						Description: "Hitman has not been run for this application",
						Content:     jsonContent(ref("Error")),
					},
					"502": {
						Description: "AI backend error",
						Content:     jsonContent(ref("Error")),
					},
					"503": {
						Description: "AI not configured",
						Content:     jsonContent(ref("Error")),
					},
					"504": {
						Description: "AI request timed out",
						Content:     jsonContent(ref("Error")),
					},
				},
			},
		},
		"/applications/{id}/score": {
			Post: &oaOperation{
				Summary:     "Score resume compatibility (Handler)",
				OperationID: "scoreApplication",
				RequestBody: &oaRequestBody{
					Required: true,
					Content: jsonContent(&oaSchema{
						Type:       "object",
						Properties: map[string]*oaSchema{"resume": ref("JSONResume")},
						Required:   []string{"resume"},
					}),
				},
				Responses: map[string]*oaResponse{
					"200": {
						Description: "Resume compatibility score",
						Content:     jsonContent(ref("ResumeScore")),
					},
					"400": {
						Description: "Missing resume in request body",
						Content:     jsonContent(ref("Error")),
					},
					"404": {
						Description: "Application not found",
						Content:     jsonContent(ref("Error")),
					},
					"422": {
						Description: "Hitman has not been run for this application",
						Content:     jsonContent(ref("Error")),
					},
					"502": {
						Description: "AI backend error",
						Content:     jsonContent(ref("Error")),
					},
					"503": {
						Description: "AI not configured",
						Content:     jsonContent(ref("Error")),
					},
					"504": {
						Description: "AI request timed out",
						Content:     jsonContent(ref("Error")),
					},
				},
			},
		},
	},
}

func jsonContent(s *oaSchema) map[string]*oaMediaType {
	return map[string]*oaMediaType{
		"application/json": {Schema: s},
	}
}

type openapiHandler struct {
	once sync.Once
	body []byte
}

func (h *openapiHandler) init() {
	h.once.Do(func() {
		b, err := json.Marshal(openAPIDocument)
		if err != nil {
			panic("openapi: failed to marshal document: " + err.Error())
		}
		h.body = b
	})
}

func (h *openapiHandler) serveJSON(w http.ResponseWriter, _ *http.Request) {
	h.init()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(h.body)
}

func (h *openapiHandler) serveYAML(w http.ResponseWriter, _ *http.Request) {
	h.init()
	w.Header().Set("Content-Type", "text/yaml")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(h.body)
}
