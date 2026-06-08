package domain

import "time"

// JDAnalysis holds structured information extracted from a job description.
type JDAnalysis struct {
	RequiredSkills  []string  `json:"required_skills,omitempty"`
	PreferredSkills []string  `json:"preferred_skills,omitempty"`
	Qualifications  []string  `json:"qualifications,omitempty"`
	Keywords        []string  `json:"keywords,omitempty"`
	CompanyName     string    `json:"company_name,omitempty"`
	RoleName        string    `json:"role_name,omitempty"`
	RawMarkdown     string    `json:"raw_markdown,omitempty"`
	AnalyzedAt      time.Time `json:"analyzed_at"`
}

// ResumeScore represents an evaluation of a resume against a job description.
type ResumeScore struct {
	Score      int       `json:"score"`
	Likelihood string    `json:"likelihood"`
	Strengths  []string  `json:"strengths,omitempty"`
	Gaps       []string  `json:"gaps,omitempty"`
	ScoredAt   time.Time `json:"scored_at"`
}
